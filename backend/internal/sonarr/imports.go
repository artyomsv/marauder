package sonarr

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/crypto"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/events"
	"github.com/artyomsv/marauder/backend/internal/metrics"
)

// Import results (artyomsv/marauder#285). A name Sonarr can read is not an
// import, so after a download completes Marauder reads from Sonarr's queue and
// history what happened to it. Sonarr imports by itself; import_help.go asks it
// to when the user turned that on.

const (
	importTick    = time.Minute
	importBatch   = 100
	importTimeout = 30 * time.Second
	// importSettle is how long a warning on an import that Sonarr still
	// retries may last before it counts as blocked.
	importSettle = 10 * time.Minute
	// importUnseen is how long Sonarr may not know a finished download.
	importUnseen = time.Hour
	// importClockSkew allows for a Sonarr clock behind ours. Older records are
	// from an earlier delivery of the same torrent, before a topic reset.
	importClockSkew = 5 * time.Minute
	maxReason       = 300
)

// importStore keeps the results. *repo.Deliveries satisfies it.
type importStore interface {
	ListOpenImports(ctx context.Context, limit int) ([]*domain.OpenImport, error)
	SetImportResult(ctx context.Context, id uuid.UUID, from, to domain.ImportState, detail string) (bool, error)
	MarkImportChecked(ctx context.Context, id uuid.UUID) error
	SetImportHelp(ctx context.Context, id uuid.UUID, since time.Time, tries int, note string) (bool, error)
}

// eventEmitter publishes an event. *events.Bus satisfies it.
type eventEmitter interface {
	Emit(ctx context.Context, ev events.Event)
}

// ImportWatcher reports what Sonarr did with finished downloads.
type ImportWatcher struct {
	log       zerolog.Logger
	master    *crypto.MasterKey
	instances libraryInstances
	store     importStore
	emit      eventEmitter
	baseURL   string
	// helpStart is how long a pass may start new help requests.
	helpStart time.Duration
}

// NewImportWatcher constructs an ImportWatcher.
func NewImportWatcher(log zerolog.Logger, master *crypto.MasterKey, instances libraryInstances, store importStore, emit eventEmitter, baseURL string) *ImportWatcher {
	return &ImportWatcher{
		log:       log.With().Str("component", "sonarr-imports").Logger(),
		master:    master,
		instances: instances,
		store:     store,
		emit:      emit,
		baseURL:   baseURL,
		helpStart: helpStart,
	}
}

// Start runs until ctx is cancelled.
func (w *ImportWatcher) Start(ctx context.Context) {
	ticker := time.NewTicker(importTick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}

// tick looks at every open import that is due. Without one it costs a single
// query.
func (w *ImportWatcher) tick(ctx context.Context) {
	open, err := w.store.ListOpenImports(ctx, importBatch)
	if err != nil {
		w.log.Warn().Err(err).Msg("list open imports failed")
		return
	}
	if len(open) == 0 {
		return
	}
	instances, err := w.instances.ListEnabled(ctx, w.master)
	if err != nil {
		w.log.Warn().Err(err).Msg("list sonarr instances failed")
		return
	}
	var waiting []blockedImport
	for _, inst := range instances {
		mine := slices.DeleteFunc(slices.Clone(open), func(d *domain.OpenImport) bool { return d.InstanceID != inst.ID })
		if len(mine) > 0 {
			waiting = append(waiting, w.checkInstance(ctx, inst, mine)...)
		}
	}
	w.help(ctx, waiting)
}

// checkInstance looks at one instance's open imports. When Sonarr does not
// answer, the state stays and the next look follows the normal schedule. It
// returns the blocked imports to help with, for which nothing is stored yet.
func (w *ImportWatcher) checkInstance(ctx context.Context, inst domain.SonarrInstance, open []*domain.OpenImport) (waiting []blockedImport) {
	log := w.log.With().Str("instance", inst.Name).Logger()
	results := w.askSonarr(ctx, log, inst, open)
	// Stored and announced on the caller's context: a result is announced only
	// by the call that stores it, so Sonarr's time limit must not end it.
	for i, a := range results {
		if b := (blockedImport{inst: inst, log: log, d: open[i], asked: a}); b.needsHelp() {
			waiting = append(waiting, b)
		} else {
			w.record(ctx, log, b.d, b.asked.result)
		}
	}
	return waiting
}

// askedImport is a judgement with the queue entry it is about, nil when Sonarr's
// queue does not have the download.
type askedImport struct {
	result importResult
	entry  *QueueItem
}

// askSonarr judges the open imports in order. It returns fewer results when
// Sonarr stops answering.
func (w *ImportWatcher) askSonarr(ctx context.Context, log zerolog.Logger, inst domain.SonarrInstance, open []*domain.OpenImport) []askedImport {
	ctx, cancel := context.WithTimeout(ctx, importTimeout)
	defer cancel()
	client := NewClient(inst.URL, inst.APIKey, importTimeout)
	queue, err := client.Queue(ctx)
	if err != nil {
		log.Warn().Err(err).Msg("read sonarr queue failed; import results unknown")
		metrics.SonarrImportsTotal.WithLabelValues("error").Inc()
		w.markChecked(open)
		return nil
	}
	results := make([]askedImport, 0, len(open))
	for i, d := range open {
		entry := findQueued(queue, d.Infohash)
		var history []HistoryRecord
		if entry == nil || entry.stuck(d, time.Now()) {
			if history, err = client.HistoryByDownloadID(ctx, d.Infohash); err != nil {
				log.Warn().Err(err).Msg("read sonarr history failed; import results unknown")
				metrics.SonarrImportsTotal.WithLabelValues("error").Inc()
				// Only this one goes to the end of the line. Those after it
				// were not looked at and stay due, so a slow Sonarr cannot
				// keep them waiting forever.
				w.markChecked(open[i : i+1])
				return results
			}
		}
		results = append(results, askedImport{judgeImport(d, entry, history, time.Now()), entry})
	}
	return results
}

// markChecked puts deliveries back in line. It has its own context, because
// the one for Sonarr may have run out.
func (w *ImportWatcher) markChecked(open []*domain.OpenImport) {
	ctx, cancel := context.WithTimeout(context.Background(), importTimeout)
	defer cancel()
	for _, d := range open {
		if err := w.store.MarkImportChecked(ctx, d.DeliveryID); err != nil {
			w.log.Warn().Err(err).Msg("store import check failed")
			return
		}
	}
}

// importResult is a judgement. An empty state means nothing new.
type importResult struct {
	state   domain.ImportState
	detail  string
	warning bool
}

// record stores one judgement and announces a change of state once.
func (w *ImportWatcher) record(ctx context.Context, log zerolog.Logger, d *domain.OpenImport, res importResult) {
	if res.state == "" || (res.state == d.State && res.detail == d.Detail) {
		w.markChecked([]*domain.OpenImport{d})
		return
	}
	won, err := w.store.SetImportResult(ctx, d.DeliveryID, d.State, res.state, res.detail)
	if err != nil {
		log.Warn().Err(err).Str("topic_id", d.TopicID.String()).Msg("store import result failed")
		return
	}
	if !won {
		return
	}
	data := map[string]any{"infohash": d.Infohash, "detail": res.detail}
	if res.state == d.State {
		w.emit.Emit(ctx, events.Event{UserID: d.UserID, TopicID: &d.TopicID, Type: events.ImportUpdated, Data: data})
		return
	}
	metrics.SonarrImportsTotal.WithLabelValues(string(res.state)).Inc()
	log.Info().Str("topic_id", d.TopicID.String()).Str("infohash", d.Infohash).
		Str("state", string(res.state)).Str("detail", res.detail).Msg("sonarr import result")
	ev := events.Event{
		UserID: d.UserID, TopicID: &d.TopicID, NotifierID: d.NotifierID,
		Type: events.ImportCompleted, Severity: "info",
		Title: d.DisplayName, Body: "Sonarr imported " + res.detail,
		Link: w.baseURL + "/topics", SourceURL: d.URL,
		Data: data,
	}
	if res.state == domain.ImportBlocked {
		ev.Type, ev.Body = events.ImportBlocked, "Sonarr did not import the download: "+res.detail
	}
	if res.warning {
		ev.Severity = "warn"
	}
	w.emit.Emit(ctx, ev)
}

func findQueued(queue []QueueItem, infohash string) *QueueItem {
	i := slices.IndexFunc(queue, func(q QueueItem) bool { return strings.EqualFold(q.DownloadID, infohash) })
	if i < 0 {
		return nil
	}
	return &queue[i]
}

// stuck reports that Sonarr stopped with the download or keeps failing on it.
func (q *QueueItem) stuck(d *domain.OpenImport, now time.Time) bool {
	switch strings.ToLower(q.TrackedDownloadState) {
	case "importblocked", "failed", "failedpending":
		return true
	case "importpending":
		// Sonarr tries again by itself, and some problems pass.
		return !strings.EqualFold(q.TrackedDownloadStatus, "ok") && now.Sub(d.Since) > importSettle
	}
	return false
}

// judgeImport decides what happened to a delivery. entry is its queue entry or
// nil; history is needed only when the entry is missing or stuck.
func judgeImport(d *domain.OpenImport, entry *QueueItem, history []HistoryRecord, now time.Time) importResult {
	if entry != nil && !entry.stuck(d, now) {
		return importResult{} // still downloading or importing
	}
	var imported []HistoryRecord
	reason := ""
	for _, r := range history {
		if r.Date.Before(d.DeliveredAt.Add(-importClockSkew)) {
			continue
		}
		switch r.EventType {
		case "downloadFolderImported":
			imported = append(imported, r)
		case "downloadFailed", "downloadIgnored":
			reason = cmp.Or(cleanReason(r.Data.Message), "the download was removed from Sonarr's queue")
		}
	}
	if entry != nil {
		reason = cmp.Or(entry.reason(), "no reason given")
	}

	switch {
	case len(imported) > 0:
		res := importResult{state: domain.ImportImported, detail: describeEpisodes(imported)}
		if s := imported[0].Series; s != nil {
			res.detail += " to " + s.Title
			if s.TVDBID != d.SeriesTVDB {
				res.detail += fmt.Sprintf(", but this topic is linked to %s", d.SeriesTitle)
				res.warning = true
			}
		}
		if entry != nil {
			res.detail += ". Sonarr keeps a warning: " + reason
		}
		return res
	case reason != "":
		return importResult{state: domain.ImportBlocked, detail: reason, warning: true}
	case now.Sub(d.Since) > importUnseen:
		return importResult{state: domain.ImportBlocked, warning: true,
			detail: "Sonarr does not see this download. Check that the topic's category is the one Sonarr watches"}
	}
	return importResult{}
}

// describeEpisodes lists the imported episodes ("S05E01, S05E02"), or only
// counts them when there are many.
func describeEpisodes(records []HistoryRecord) string {
	const listed = 12
	var names []string
	for _, r := range records {
		if r.Episode != nil {
			names = append(names, fmt.Sprintf("S%02dE%02d", r.Episode.SeasonNumber, r.Episode.EpisodeNumber))
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	if len(names) == 0 || len(names) > listed {
		return fmt.Sprintf("%d episodes", max(len(names), len(records)))
	}
	return strings.Join(names, ", ")
}

// reason joins Sonarr's messages about a queue entry, each once.
func (q *QueueItem) reason() string {
	texts := []string{q.ErrorMessage}
	for _, m := range q.StatusMessages {
		if len(m.Messages) == 0 {
			texts = append(texts, m.Title)
		}
		texts = append(texts, m.Messages...)
	}
	var out []string
	for _, text := range texts {
		if text = strings.TrimRight(cleanReason(text), "."); text != "" && !slices.Contains(out, text) {
			out = append(out, text)
		}
	}
	return capReason(strings.Join(out, "; "))
}

// linkRe finds links. A tracker or indexer link can carry a passkey or an API
// key, and a notification goes to third parties.
var linkRe = regexp.MustCompile(`(?i)\b(?:[a-z][a-z0-9+.-]*://|magnet:)\S+`)

func cleanReason(s string) string {
	return capReason(strings.Join(strings.Fields(linkRe.ReplaceAllString(s, "(link)")), " "))
}

func capReason(s string) string {
	if r := []rune(s); len(r) > maxReason {
		return string(r[:maxReason-1]) + "…"
	}
	return s
}
