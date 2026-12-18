package sonarr

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/crypto"
	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/events"
	"github.com/artyomsv/marauder/backend/internal/metrics"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

// Cleanup of topics whose series left Sonarr (artyomsv/marauder#297). Off by
// default. It can delete topics without a person asking for it, so nothing
// counts as "gone" except an answer from Sonarr, given twice: by the library
// sweep that started the grace period and by a lookup right before the act.

const (
	cleanupTick = 5 * time.Minute
	// sweepEvery is the pause between two looks at one instance's library.
	sweepEvery = time.Hour
	// cleanupBatch bounds the topics one sweep deletes or pauses.
	cleanupBatch = 20
	// massMissingMin is how many linked series must be gone before "most of
	// them are gone" is taken as a sign of another Sonarr behind the same URL.
	massMissingMin = 5
)

// Reasons to leave everything alone, also the metric labels.
const (
	holdEmptyLibrary = "hold_empty_library"
	holdMassMissing  = "hold_mass_missing"
)

// cleanupStore keeps the marks. *repo.SonarrLinks satisfies it.
type cleanupStore interface {
	LinkedSeries(ctx context.Context, instanceID uuid.UUID) ([]int, error)
	ClearReturned(ctx context.Context, instanceID uuid.UUID, present []int) ([]repo.MissingLink, error)
	MarkMissing(ctx context.Context, instanceID uuid.UUID, url string, present []int) ([]repo.MissingLink, error)
	ListDueForCleanup(ctx context.Context, instanceID uuid.UUID, limit int) ([]repo.MissingLink, error)
	RemoveMissingTopic(ctx context.Context, instanceID uuid.UUID, url string, m repo.MissingLink) (*repo.MissingLink, error)
	PauseMissingTopic(ctx context.Context, instanceID uuid.UUID, url string, m repo.MissingLink) (*repo.MissingLink, error)
}

// auditRecorder writes an audit entry. *audit.Logger satisfies it.
type auditRecorder interface {
	Generic(userID *uuid.UUID, action, targetType, targetID, result string, details map[string]any)
}

// Cleaner deletes or pauses topics whose linked series is no longer in Sonarr.
type Cleaner struct {
	log       zerolog.Logger
	master    *crypto.MasterKey
	instances libraryInstances
	admin     adminResolver
	store     cleanupStore
	emit      eventEmitter
	audit     auditRecorder
	baseURL   string
	timeout   time.Duration

	// Only the loop's goroutine touches these two.
	lastSweep map[uuid.UUID]time.Time
	// held is the hold an instance is in, so it is announced once.
	held map[uuid.UUID]string
}

// NewCleaner constructs a Cleaner.
func NewCleaner(log zerolog.Logger, master *crypto.MasterKey, instances libraryInstances, admin adminResolver, store cleanupStore, emit eventEmitter, audit auditRecorder, baseURL string, httpTimeout time.Duration) *Cleaner {
	return &Cleaner{
		log:       log.With().Str("component", "sonarr-cleanup").Logger(),
		master:    master,
		instances: instances,
		admin:     admin,
		store:     store,
		emit:      emit,
		audit:     audit,
		baseURL:   baseURL,
		timeout:   httpTimeout,
		lastSweep: map[uuid.UUID]time.Time{},
		held:      map[uuid.UUID]string{},
	}
}

// Start runs until ctx is cancelled.
func (c *Cleaner) Start(ctx context.Context) {
	ticker := time.NewTicker(cleanupTick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			c.tick(ctx, now)
		}
	}
}

// tick sweeps every instance that is due. With the cleanup off everywhere it
// costs a single query.
func (c *Cleaner) tick(ctx context.Context, now time.Time) {
	instances, err := c.instances.ListEnabled(ctx, c.master)
	if err != nil {
		c.log.Warn().Err(err).Msg("list sonarr instances failed")
		return
	}
	active := map[uuid.UUID]bool{}
	for _, inst := range instances {
		if !inst.CleanupMissing || inst.URL == "" || inst.APIKey == "" {
			continue
		}
		active[inst.ID] = true
		if last, ok := c.lastSweep[inst.ID]; ok && now.Sub(last) < sweepEvery {
			continue
		}
		c.lastSweep[inst.ID] = now
		result, err := c.sweep(ctx, inst)
		if err != nil {
			c.log.Warn().Err(err).Str("instance", inst.Name).Msg("sonarr cleanup failed; trying again later")
			result = "error"
		}
		metrics.SonarrCleanupSweepsTotal.WithLabelValues(result).Inc()
	}
	// An instance that is switched off and on again starts over.
	maps.DeleteFunc(c.lastSweep, func(id uuid.UUID, _ time.Time) bool { return !active[id] })
	maps.DeleteFunc(c.held, func(id uuid.UUID, _ string) bool { return !active[id] })
}

// sweep compares one instance's library with the series its topics are linked
// to. Any error ends it: what was not proven is looked at again next time.
func (c *Cleaner) sweep(ctx context.Context, inst domain.SonarrInstance) (result string, err error) {
	client := NewClient(inst.URL, inst.APIKey, c.timeout)
	library, err := client.ListSeries(ctx)
	if err != nil {
		return "", err
	}
	// The TVDB id alone makes a series present: one that Sonarr returns
	// without a title is odd, but not gone.
	var present []int
	for _, s := range library {
		if s.TVDBID > 0 {
			present = append(present, s.TVDBID)
		}
	}
	linked, err := c.store.LinkedSeries(ctx, inst.ID)
	if err != nil {
		return "", err
	}
	missing, hold := judgeLibrary(linked, present)
	if hold != "" {
		c.announceHold(ctx, inst, hold, missing, len(linked))
		return hold, nil
	}
	delete(c.held, inst.ID)

	returned, err := c.store.ClearReturned(ctx, inst.ID, present)
	if err != nil {
		return "", err
	}
	c.announceReturned(ctx, inst, returned)

	marked, err := c.store.MarkMissing(ctx, inst.ID, inst.URL, present)
	if err != nil {
		return "", err
	}
	for _, m := range marked {
		c.announceMissing(ctx, inst, m)
	}
	return "ok", c.cleanUpDue(ctx, inst, client)
}

// judgeLibrary counts the linked series the library does not have, and names
// the reason when the answer looks like a new or another Sonarr rather than
// like series a person removed.
func judgeLibrary(linked, present []int) (missing int, hold string) {
	have := make(map[int]bool, len(present))
	for _, id := range present {
		have[id] = true
	}
	for _, id := range linked {
		if !have[id] {
			missing++
		}
	}
	switch {
	case len(present) == 0:
		hold = holdEmptyLibrary
	case missing >= massMissingMin && missing*2 > len(linked):
		hold = holdMassMissing
	}
	return missing, hold
}

// cleanUpDue deletes or pauses the topics whose grace period is over.
func (c *Cleaner) cleanUpDue(ctx context.Context, inst domain.SonarrInstance, client *Client) error {
	due, err := c.store.ListDueForCleanup(ctx, inst.ID, cleanupBatch)
	if err != nil {
		return err
	}
	act := c.store.RemoveMissingTopic
	if inst.CleanupAction == domain.SonarrCleanupPause {
		act = c.store.PauseMissingTopic
	}
	for _, m := range due {
		found, err := client.SeriesByTVDBID(ctx, m.TVDBID)
		if err != nil {
			return err
		}
		if found != nil {
			returned, err := c.store.ClearReturned(ctx, inst.ID, []int{m.TVDBID})
			if err != nil {
				return err
			}
			c.announceReturned(ctx, inst, returned)
			continue
		}
		done, err := act(ctx, inst.ID, inst.URL, m)
		if err != nil {
			return err
		}
		if done == nil {
			metrics.SonarrCleanupLinksTotal.WithLabelValues("unchanged").Inc()
			continue
		}
		c.announceDone(ctx, inst, *done)
	}
	return nil
}

func (c *Cleaner) announceMissing(ctx context.Context, inst domain.SonarrInstance, m repo.MissingLink) {
	metrics.SonarrCleanupLinksTotal.WithLabelValues("marked").Inc()
	action := "deleted"
	if inst.CleanupAction == domain.SonarrCleanupPause {
		action = "paused"
	}
	after := m.MissingSince.UTC().AddDate(0, 0, inst.CleanupGraceDays).Format(time.DateOnly)
	c.logTopic(inst, m).Str("cleanup_after", after).Msg("linked series is no longer in sonarr; grace period started")
	ev := c.topicEvent(events.SeriesMissing, m)
	ev.Severity = "warn"
	ev.Title = "Series no longer in Sonarr: " + m.SeriesTitle
	ev.Body = fmt.Sprintf("%q will be %s after %s unless the series returns to %s. To prevent this, link the topic to another series or remove the link.",
		m.DisplayName, action, after, inst.Name)
	c.emit.Emit(ctx, ev)
}

func (c *Cleaner) announceReturned(ctx context.Context, inst domain.SonarrInstance, links []repo.MissingLink) {
	for _, m := range links {
		metrics.SonarrCleanupLinksTotal.WithLabelValues("returned").Inc()
		c.logTopic(inst, m).Msg("linked series is back in sonarr")
		ev := c.topicEvent(events.SeriesReturned, m)
		ev.Title = "Series is back in Sonarr: " + m.SeriesTitle
		ev.Body = fmt.Sprintf("%q stays as it is.", m.DisplayName)
		if m.TopicStatus == domain.TopicStatusPaused {
			ev.Body = fmt.Sprintf("%q is still paused. Resume it to get updates again.", m.DisplayName)
		}
		c.emit.Emit(ctx, ev)
	}
}

// announceDone reports a deleted or paused topic. The history of a deleted
// topic is deleted with it, so the audit entry is what remains. Every admin can
// read that entry, so it has only the public address: an indexer link carries
// the user's apikey.
func (c *Cleaner) announceDone(ctx context.Context, inst domain.SonarrInstance, m repo.MissingLink) {
	typ, title, outcome, action := events.TopicRemoved, "Topic deleted: ", "removed", "topic_removed_series_missing"
	if inst.CleanupAction == domain.SonarrCleanupPause {
		typ, title, outcome, action = events.TopicPaused, "Topic paused: ", "paused", "topic_paused_series_missing"
	}
	since := m.MissingSince.UTC().Format(time.DateOnly)
	metrics.SonarrCleanupLinksTotal.WithLabelValues(outcome).Inc()
	c.logTopic(inst, m).Str("missing_since", since).Str("outcome", outcome).Msg("cleaned up a topic whose series left sonarr")
	c.audit.Generic(&m.UserID, action, "topic", m.TopicID.String(), "success", map[string]any{
		"display_name": m.DisplayName, "url": registry.PublicSourceURL(m.URL), "series": m.SeriesTitle, "tvdb_id": m.TVDBID,
		"instance": inst.Name, "missing_since": since,
	})
	ev := c.topicEvent(typ, m)
	ev.Severity = "warn"
	ev.Title = title + m.DisplayName
	ev.Body = fmt.Sprintf("%q has been missing from %s since %s. Torrents and files were not touched.", m.SeriesTitle, inst.Name, since)
	if typ == events.TopicPaused {
		ev.Body += " Resume the topic to keep it running."
	}
	c.emit.Emit(ctx, ev)
}

// announceHold tells the instance's owner once that the cleanup does nothing.
func (c *Cleaner) announceHold(ctx context.Context, inst domain.SonarrInstance, hold string, missing, linked int) {
	c.log.Warn().Str("instance", inst.Name).Str("reason", hold).Int("missing", missing).Int("linked", linked).
		Msg("sonarr cleanup on hold")
	if linked == 0 || c.held[inst.ID] == hold {
		return
	}
	owner, err := instanceOwner(ctx, c.admin, inst)
	if err != nil {
		c.log.Warn().Err(err).Str("instance", inst.Name).Msg("no owner to tell about the hold")
		return
	}
	c.held[inst.ID] = hold
	reason := "Sonarr answered with an empty library."
	if hold == holdMassMissing {
		reason = fmt.Sprintf("%d of %d linked series are missing at once.", missing, linked)
	}
	c.emit.Emit(ctx, events.Event{
		UserID: owner, Type: events.CleanupHeld, Severity: "warn",
		Title: "Sonarr cleanup on hold: " + inst.Name,
		Body:  reason + " This looks like a new or another Sonarr, so no topic was changed. If you removed these series yourself, delete their topics or remove their links by hand.",
		Link:  c.baseURL + "/topics",
	})
}

func (c *Cleaner) topicEvent(typ events.Type, m repo.MissingLink) events.Event {
	return events.Event{
		UserID: m.UserID, TopicID: &m.TopicID, NotifierID: m.NotifierID, Type: typ,
		Link: c.baseURL + "/topics", SourceURL: m.URL,
		Data: map[string]any{"series": m.SeriesTitle},
	}
}

func (c *Cleaner) logTopic(inst domain.SonarrInstance, m repo.MissingLink) *zerolog.Event {
	return c.log.Info().Str("instance", inst.Name).Str("topic_id", m.TopicID.String()).
		Str("topic", m.DisplayName).Str("series", m.SeriesTitle).Int("tvdb_id", m.TVDBID)
}

// instanceOwner returns the instance's configured owner, falling back to the
// first admin.
func instanceOwner(ctx context.Context, admin adminResolver, inst domain.SonarrInstance) (uuid.UUID, error) {
	if inst.OwnerUserID != nil {
		return *inst.OwnerUserID, nil
	}
	first, err := admin.GetInitialAdmin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	return first.ID, nil
}
