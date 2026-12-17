package sonarr

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/crypto"
	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/releasetitle"
)

// Readable titles (artyomsv/marauder#283). Sonarr matches a download without
// grab history by its name in the client, reads that name once, and keeps the
// answer: a torrent renamed after Sonarr has seen it stays blocked. So the name
// is made and checked before the torrent is added.

// titleTimeout bounds the database reads and Sonarr requests for one title. A
// delivery must not wait long for an optional name.
const titleTimeout = 10 * time.Second

// Title results (marauder_scheduler_sonarr_title_total).
const (
	TitleSet          = "set"
	TitleNoClient     = "unsupported_client"
	TitleNumbering    = "unsupported_numbering"
	TitleNoEpisodes   = "no_episodes"
	TitleMixedQuality = "mixed_quality"
	TitleMismatch     = "mismatch"
	TitleError        = "error"
)

// TitleRequest describes one delivery.
type TitleRequest struct {
	TopicID      uuid.UUID
	TrackerTitle string
	TorrentName  string
	// Files are the files this delivery downloads, nil when unknown.
	Files []domain.TorrentFile
	// ClientCanName is false when the client cannot name a torrent on add.
	ClientCanName bool
}

// TitleResult is the answer. An empty Result means the feature is off for the
// topic. Title is set only with TitleSet; Note is for the user.
type TitleResult struct {
	Title  string
	Result string
	Note   string
	// Numbering is what the files or the title contain ("S04E01-E03"), empty
	// when unclear. Gaps reports episodes in that range that the files lack.
	Numbering string
	Gaps      bool
	// Formats are the custom formats that Sonarr matches to Title. LostFormats
	// match the tracker's title but not Title.
	Formats     []string
	LostFormats []string
}

// titleLinks reads a topic's link. *repo.SonarrLinks satisfies it.
type titleLinks interface {
	Get(ctx context.Context, topicID uuid.UUID) (*domain.SonarrLink, error)
}

// titleInstances reads an instance. *repo.SonarrInstances satisfies it.
type titleInstances interface {
	Get(ctx context.Context, master *crypto.MasterKey, id uuid.UUID) (*domain.SonarrInstance, error)
}

// Titler names deliveries of topics that are linked to a Sonarr series.
type Titler struct {
	log       zerolog.Logger
	master    *crypto.MasterKey
	links     titleLinks
	instances titleInstances
}

// NewTitler constructs a Titler.
func NewTitler(log zerolog.Logger, master *crypto.MasterKey, links titleLinks, instances titleInstances) *Titler {
	return &Titler{
		log:       log.With().Str("component", "sonarr-titles").Logger(),
		master:    master,
		links:     links,
		instances: instances,
	}
}

// keptName starts the note about a torrent that keeps its own name.
const keptName = "Kept the tracker's torrent name: "

func keepName(result, reason string) TitleResult {
	return TitleResult{Result: result, Note: keptName + reason + "."}
}

// ReleaseTitle returns the name to give a delivery. Every problem keeps the
// torrent's own name: the delivery itself must never depend on Sonarr.
func (t *Titler) ReleaseTitle(ctx context.Context, req TitleRequest) TitleResult {
	ctx, cancel := context.WithTimeout(ctx, titleTimeout)
	defer cancel()
	log := t.log.With().Str("topic_id", req.TopicID.String()).Logger()

	link, err := t.links.Get(ctx, req.TopicID)
	if errors.Is(err, repo.ErrNotFound) {
		return TitleResult{}
	}
	if err != nil {
		// Whether the feature is on is unknown, so there is no note.
		log.Warn().Err(err).Msg("read sonarr link failed; torrent keeps its name")
		return TitleResult{Result: TitleError}
	}
	if !link.NormalizeTitle {
		return TitleResult{}
	}
	inst, err := t.instances.Get(ctx, t.master, link.InstanceID)
	if err != nil {
		log.Warn().Err(err).Msg("read sonarr instance failed; torrent keeps its name")
		return keepName(TitleError, "the Sonarr settings could not be read")
	}
	if !inst.Enabled {
		return TitleResult{}
	}
	return proposeTitle(ctx, log, inst, link.Series, req)
}

// proposeTitle builds the name for a delivery of series and lets the instance
// confirm it.
func proposeTitle(ctx context.Context, log zerolog.Logger, inst *domain.SonarrInstance, series domain.SonarrSeries, req TitleRequest) TitleResult {
	if !req.ClientCanName {
		return keepName(TitleNoClient, "this client cannot name a torrent")
	}
	if series.Type != "standard" {
		return keepName(TitleNumbering, fmt.Sprintf("%q numbering is not supported yet", series.Type))
	}

	title, err := releasetitle.Build(releasetitle.Input{
		Series: series, TrackerTitle: req.TrackerTitle, TorrentName: req.TorrentName, Files: req.Files,
	})
	switch {
	case errors.Is(err, releasetitle.ErrNoNumbering):
		return keepName(TitleNoEpisodes, "its seasons and episodes are not clear")
	case errors.Is(err, releasetitle.ErrMixedQuality):
		return keepName(TitleMixedQuality, "it names more than one quality")
	case err != nil:
		log.Warn().Err(err).Msg("build title failed; torrent keeps its name")
		return keepName(TitleError, "no title could be built")
	}

	// Every answer from here on says what the delivery contains.
	answer := func(res TitleResult) TitleResult {
		res.Numbering, res.Gaps = title.Numbering.String(), title.Numbering.Gaps
		return res
	}
	client := NewClient(inst.URL, inst.APIKey, titleTimeout)
	candidates := []string{title.String()}
	if withYear, ok := title.WithYear(); ok {
		candidates = append(candidates, withYear)
	}
	for _, name := range candidates {
		parsed, err := client.Parse(ctx, name)
		if err != nil {
			log.Warn().Err(err).Msg("sonarr title check failed; torrent keeps its name")
			return answer(keepName(TitleError, "Sonarr did not answer"))
		}
		if parsed.matches(series.TVDBID, title.Numbering) {
			note := "Name for Sonarr: " + name
			if title.Numbering.Gaps {
				note += "\nSome episodes in this range are not in the torrent, so Sonarr may keep a warning after the import."
			}
			res := TitleResult{Title: name, Result: TitleSet, Formats: formatNames(parsed)}
			res.LostFormats = lostFormats(ctx, log, client, title.TrackerText(), res.Formats)
			if len(res.LostFormats) > 0 {
				note += "\nSonarr matches these custom formats to the tracker's title, but not to this name: " + strings.Join(res.LostFormats, ", ") + "."
			}
			res.Note = note
			return answer(res)
		}
		log.Debug().Str("title", name).Msg("sonarr reads this title as another release")
	}
	return answer(keepName(TitleMismatch, fmt.Sprintf("Sonarr does not match the new name to %q", series.Title)))
}

// lostFormats asks Sonarr which custom formats match the tracker's own text but
// not the new name, whose formats are kept. A right series and episode do not
// show that nothing was lost. The answer is only for the user, so a failed
// request does not stop the name.
func lostFormats(ctx context.Context, log zerolog.Logger, client *Client, trackerText string, kept []string) []string {
	if trackerText == "" {
		return nil
	}
	parsed, err := client.Parse(ctx, trackerText)
	if err != nil {
		log.Warn().Err(err).Msg("sonarr custom format check failed")
		return nil
	}
	return slices.DeleteFunc(formatNames(parsed), func(name string) bool { return slices.Contains(kept, name) })
}

func formatNames(p *ParseResult) []string {
	names := make([]string, 0, len(p.Formats))
	for _, f := range p.Formats {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	return names
}

// matches reports whether Sonarr read exactly the series and the episodes the
// title was built from.
func (p *ParseResult) matches(tvdbID int, n releasetitle.Numbering) bool {
	if p.Series == nil || p.Series.TVDBID != tvdbID || p.Episode == nil || p.Episode.SeasonNumber != n.FirstSeason {
		return false
	}
	if n.WholeSeasons() {
		return p.Episode.FullSeason
	}
	got := p.Episode.EpisodeNumbers
	return len(got) == n.LastEpisode-n.FirstEpisode+1 && got[0] == n.FirstEpisode && got[len(got)-1] == n.LastEpisode
}
