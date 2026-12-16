package scheduler

import (
	"context"

	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/metrics"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
	"github.com/artyomsv/marauder/backend/internal/sonarr"
	"github.com/artyomsv/marauder/backend/internal/torrentmeta"
)

// releaseTitler names a delivery so Sonarr can match it to the topic's series
// (artyomsv/marauder#283). *sonarr.Titler satisfies it.
type releaseTitler interface {
	ReleaseTitle(ctx context.Context, req sonarr.TitleRequest) sonarr.TitleResult
}

// SetReleaseTitler wires the Sonarr title step. Without it every torrent keeps
// its own name. Call before Start.
func (s *Scheduler) SetReleaseTitler(t releaseTitler) { s.titler = t }

// planTitle decides the name the client shows for one payload: "" keeps the
// torrent's own. It runs before the pre-submit check-state guard, like the
// other plans, because it reads the database and asks Sonarr.
func (s *Scheduler) planTitle(ctx context.Context, log zerolog.Logger, t *domain.Topic, trackerTitle string, clientPlugin registry.Client, payload *domain.Payload, plan deliveryPlan) (title, note string) {
	if s.titler == nil {
		return "", ""
	}
	if trackerTitle == "" {
		trackerTitle = t.DisplayName
	}
	torrentName, files := payload.FileName, plan.files
	if payload.MagnetURI == "" {
		if name, _, err := torrentmeta.RootName(payload.TorrentFile); err == nil {
			torrentName = name
		}
	}
	if plan.selection != nil {
		// Only the new files download, and a title that promised the old
		// episodes too would leave Sonarr waiting for them.
		if fresh := newFiles(files, plan.selection.skip); len(fresh) > 0 {
			files = fresh
		}
	}
	_, canName := clientPlugin.(registry.WithTitle)
	res := s.titler.ReleaseTitle(ctx, sonarr.TitleRequest{
		TopicID: t.ID, TrackerTitle: trackerTitle, TorrentName: torrentName, Files: files, ClientCanName: canName,
	})
	if res.Result == "" {
		return "", ""
	}
	metrics.SchedulerSonarrTitleTotal.WithLabelValues(clientPlugin.Name(), res.Result).Inc()
	log.Info().Str("client", clientPlugin.Name()).Str("result", res.Result).
		Str("tracker_title", trackerTitle).Str("torrent_name", torrentName).Str("title", res.Title).
		Msg("sonarr title")
	return res.Title, res.Note
}

// newFiles returns the entries of files that are not in skip.
func newFiles(files, skip []domain.TorrentFile) []domain.TorrentFile {
	old := make(map[domain.TorrentFile]struct{}, len(skip))
	for _, f := range skip {
		old[f] = struct{}{}
	}
	var out []domain.TorrentFile
	for _, f := range files {
		if _, ok := old[f]; !ok {
			out = append(out, f)
		}
	}
	return out
}
