package sonarr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/metrics"
	"github.com/artyomsv/marauder/backend/internal/releasetitle"
)

// Help for blocked imports (artyomsv/marauder#286). Sonarr reads a download's
// name once, so a torrent it could not match stays blocked. With the help on,
// Marauder does what a user does in Sonarr's manual import: it says which
// episode each file is. Nothing is guessed, and every rejection of Sonarr
// stops a file.

const (
	// maxHelpTries bounds the attempts per watch. Sonarr works on an accepted
	// request in the background, and one can fail for a reason that passes.
	maxHelpTries = 3
	// helpTimeout is long because Sonarr opens every file to list it.
	helpTimeout = 90 * time.Second
	// helpStart is how long one pass starts new requests. A started one ends.
	helpStart = 30 * time.Second
)

// refusal is why Marauder does not help with a download. Trying again would
// end the same way.
type refusal string

func (r refusal) Error() string { return string(r) }

// blockedImport is a blocked download that waits for help.
type blockedImport struct {
	inst  domain.SonarrInstance
	log   zerolog.Logger
	d     *domain.OpenImport
	asked askedImport
}

// needsHelp also adds the note of the last attempt to the judgement when there
// is no attempt left.
func (b *blockedImport) needsHelp() bool {
	if !b.inst.ImportHelp || b.asked.result.state != domain.ImportBlocked || b.asked.entry == nil || !b.asked.entry.importable() {
		return false
	}
	if b.d.HelpTries < maxHelpTries {
		return true
	}
	b.asked.result.detail += ". Import help: " + b.d.HelpNote
	return false
}

// help asks for the waiting imports one by one, after all normal results of
// the pass. Sonarr can need long to list files, so after helpStart the others
// wait for a later pass and keep their attempts.
func (w *ImportWatcher) help(ctx context.Context, waiting []blockedImport) {
	started := time.Now()
	for _, b := range waiting {
		if time.Since(started) >= w.helpStart {
			w.markChecked([]*domain.OpenImport{b.d})
			continue
		}
		w.record(ctx, b.log, b.d, w.helpOne(ctx, b))
	}
}

// helpOne returns an empty result while there is hope, otherwise the judgement
// with a word about the help.
func (w *ImportWatcher) helpOne(ctx context.Context, b blockedImport) importResult {
	hctx, cancel := context.WithTimeout(ctx, helpTimeout)
	imported, err := requestImport(hctx, b.log, &b.inst, b.d, b.asked.entry)
	cancel()
	result, tries, note := "asked", b.d.HelpTries+1, ""
	var reason refusal
	switch {
	case errors.As(err, &reason):
		result, tries, note = "refused", maxHelpTries, string(reason)
	case err != nil:
		b.log.Warn().Err(err).Msg("help with a blocked import failed")
		result, note = "error", "Sonarr did not answer the import request"
	default:
		note = "Marauder asked Sonarr to import " + imported + ", but it is still not done"
	}
	metrics.SonarrImportHelpTotal.WithLabelValues(result).Inc()
	b.log.Info().Str("topic_id", b.d.TopicID.String()).Str("infohash", b.d.Infohash).
		Str("result", result).Str("note", note).Int("tries", tries).Msg("sonarr import help")
	current, err := w.store.SetImportHelp(ctx, b.d.DeliveryID, b.d.Since, tries, note)
	if err != nil {
		b.log.Warn().Err(err).Msg("store import help failed")
	}
	if result != "refused" || (err == nil && !current) {
		return importResult{}
	}
	b.asked.result.detail += ". Import help: " + note
	return b.asked.result
}

// importable reports that the files are there and only the import is stuck.
func (q *QueueItem) importable() bool {
	return strings.HasPrefix(strings.ToLower(q.TrackedDownloadState), "import")
}

// requestImport assigns the episodes of a blocked download and asks Sonarr to
// import the files it has no objection to. It returns what it asked for.
func requestImport(ctx context.Context, log zerolog.Logger, inst *domain.SonarrInstance, d *domain.OpenImport, entry *QueueItem) (string, error) {
	client := NewClient(inst.URL, inst.APIKey, helpTimeout)
	found, err := client.SeriesByTVDBID(ctx, d.SeriesTVDB)
	if err != nil {
		return "", err
	}
	series, ok := found.toDomain()
	if !ok {
		return "", refusal("Sonarr does not have the linked series")
	}
	files, err := client.ImportFiles(ctx, d.Infohash)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", refusal("Sonarr finds no video files in the download")
	}

	names := d.DisplayName + "\n" + entry.Title
	files = withoutSamples(files, names)

	// The same rules as for a name on delivery: clear episodes, one quality,
	// and Sonarr reads the result as this series.
	req := TitleRequest{TopicID: d.TopicID, TrackerTitle: d.DisplayName, TorrentName: entry.Title, ClientCanName: true}
	for _, f := range files {
		req.Files = append(req.Files, domain.TorrentFile{Path: f.RelativePath, Size: f.Size})
	}
	proposal := proposeTitle(ctx, log, inst, series, req)
	switch proposal.Result {
	case TitleSet:
	case TitleError:
		return "", fmt.Errorf("no title: %s", proposal.Note)
	default:
		return "", refusal(strings.TrimSuffix(strings.TrimPrefix(proposal.Note, keptName), "."))
	}
	release, err := client.Parse(ctx, proposal.Title)
	if err != nil {
		return "", err
	}
	if release.Episode == nil || !knownQuality(release.Episode.Quality) {
		return "", refusal("the release does not name its quality")
	}

	assignments, err := assignEpisodes(ctx, client, series.ID, d, names, files, release.Episode)
	if err != nil {
		return "", err
	}
	checked, err := client.CheckAssignments(ctx, assignments)
	if err != nil {
		return "", err
	}
	accepted, reasons := withoutRejections(assignments, checked)
	if len(accepted) == 0 {
		return "", refusal(capReason(strings.Join(reasons, "; ")))
	}
	if err := client.RunManualImport(ctx, accepted); err != nil {
		return "", err
	}
	return fmt.Sprintf("%d of %d files", len(accepted), len(files)), nil
}

// withoutSamples leaves out sample files. A sample has its episode's number and
// often another quality, but is not a second copy. Sonarr marks samples only
// when it knows the series, so the name counts too, but an episode's title can
// hold the word: a file with an episode that no other file has stays.
func withoutSamples(files []ImportFile, title string) []ImportFile {
	if rest := slices.DeleteFunc(slices.Clone(files), ImportFile.rejectedAsSample); len(rest) > 0 {
		files = rest
	}
	type number struct{ season, episode int }
	elsewhere := map[number]bool{}
	for _, f := range files {
		if season, episodes, ok := releasetitle.FileEpisodes(f.RelativePath, title); ok && !f.namedSample() {
			for _, e := range episodes {
				elsewhere[number{season, e}] = true
			}
		}
	}
	return slices.DeleteFunc(slices.Clone(files), func(f ImportFile) bool {
		if !f.namedSample() {
			return false
		}
		season, episodes, ok := releasetitle.FileEpisodes(f.RelativePath, title)
		if !ok {
			return len(elsewhere) > 0
		}
		return !slices.ContainsFunc(episodes, func(e int) bool { return !elsewhere[number{season, e}] })
	})
}

// knownQuality reports that a quality is not Sonarr's "Unknown" (id 0).
func knownQuality(raw json.RawMessage) bool {
	var q struct {
		Quality struct {
			ID int `json:"id"`
		} `json:"quality"`
	}
	return json.Unmarshal(raw, &q) == nil && q.Quality.ID != 0
}

// assignEpisodes maps each file with a clear episode to the library. Files
// without one stay out, and so do files that are in the library already.
func assignEpisodes(ctx context.Context, client *Client, seriesID int, d *domain.OpenImport, names string, files []ImportFile, release *ParsedEpisode) ([]ImportAssignment, error) {
	episodes, err := client.Episodes(ctx, seriesID)
	if err != nil {
		return nil, err
	}
	library, err := client.EpisodeFiles(ctx, seriesID)
	if err != nil {
		return nil, err
	}
	type number struct{ season, episode int }
	known := make(map[number]SeriesEpisode, len(episodes))
	for _, e := range episodes {
		known[number{e.SeasonNumber, e.EpisodeNumber}] = e
	}
	sizes := make(map[int]int64, len(library))
	for _, f := range library {
		sizes[f.ID] = f.Size
	}

	var out []ImportAssignment
	taken := map[int]bool{}
	present := 0
	for _, f := range files {
		season, numbers, ok := releasetitle.FileEpisodes(f.RelativePath, names)
		if !ok {
			continue
		}
		var ids []int
		same := true
		for _, n := range numbers {
			e, ok := known[number{season, n}]
			if !ok {
				return nil, refusal(fmt.Sprintf("Sonarr has no episode S%02dE%02d", season, n))
			}
			if taken[e.ID] {
				return nil, refusal(fmt.Sprintf("two files are S%02dE%02d", season, n))
			}
			taken[e.ID] = true
			ids = append(ids, e.ID)
			same = same && e.EpisodeFileID != 0 && sizes[e.EpisodeFileID] == f.Size
		}
		if same {
			present++
			continue
		}
		out = append(out, ImportAssignment{
			ID: f.ID, Path: f.Path, FolderName: f.FolderName,
			SeriesID: seriesID, SeasonNumber: season, EpisodeIDs: ids,
			Quality: release.Quality, Languages: release.Languages, ReleaseGroup: release.ReleaseGroup,
			IndexerFlags: f.IndexerFlags, ReleaseType: f.ReleaseType, DownloadID: strings.ToUpper(d.Infohash),
		})
	}
	if len(out) == 0 {
		if present > 0 {
			return nil, refusal("every file is in the library already")
		}
		return nil, refusal("its seasons and episodes are not clear")
	}
	return out, nil
}

// withoutRejections returns the assignments Sonarr has no objection to, and its
// objections to the others. A file missing from the answer was not approved.
func withoutRejections(assignments []ImportAssignment, checked []ImportFile) (accepted []ImportAssignment, reasons []string) {
	for _, a := range assignments {
		i := slices.IndexFunc(checked, func(f ImportFile) bool { return f.Path == a.Path })
		if i < 0 {
			reasons = append(reasons, "Sonarr did not check every file")
			continue
		}
		if len(checked[i].Rejections) == 0 {
			accepted = append(accepted, a)
			continue
		}
		for _, r := range checked[i].Rejections {
			reasons = append(reasons, strings.TrimRight(cleanReason(r.Reason), "."))
		}
	}
	slices.Sort(reasons)
	return accepted, slices.Compact(reasons)
}
