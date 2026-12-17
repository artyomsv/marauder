// Package releasetitle builds a torrent name that Sonarr can match to a
// series (artyomsv/marauder#283). Tracker titles are localized, carry a season
// year that is not the series year, and describe episodes in ways Sonarr does
// not read. The built name has the canonical series title, the episodes from
// the torrent's own files, and the release properties the tracker names.
//
// The package is pure: it reads no network and no database. Whether Sonarr
// really matches the name is for the caller to ask Sonarr.
package releasetitle

import (
	"strconv"
	"strings"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// maxLength keeps the name inside what clients and file systems accept.
const maxLength = 240

// Input is what is known about one delivery. Files are the files this delivery
// downloads, nil when unknown (a magnet).
type Input struct {
	Series       domain.SonarrSeries
	TrackerTitle string
	TorrentName  string
	Files        []domain.TorrentFile
}

// Title is a built release name.
type Title struct {
	Numbering Numbering
	series    string
	year      int
	evidence  evidence
}

// Build reads the input. ErrNoNumbering and ErrMixedQuality mean the delivery
// is ambiguous and must keep its own name.
func Build(in Input) (*Title, error) {
	videos := VideoFiles(in.Files)
	n, err := readNumbering(videos, in.Files != nil, in.TrackerTitle+"\n"+in.TorrentName)
	if err != nil {
		return nil, err
	}
	ev, err := readEvidence(in, videos)
	if err != nil {
		return nil, err
	}
	return &Title{
		Numbering: n,
		series:    strings.Join(strings.Fields(strings.NewReplacer("/", " ", `\`, " ").Replace(in.Series.Title)), " "),
		year:      in.Series.Year,
		evidence:  ev,
	}, nil
}

// String is the release name without the series year.
func (t *Title) String() string { return t.render(t.series) }

// WithYear is the release name with the series' premiere year, for a series
// that shares its name with another one. ok is false when there is no year or
// the title already ends with it.
func (t *Title) WithYear() (name string, ok bool) {
	year := "(" + strconv.Itoa(t.year) + ")"
	if t.year == 0 || strings.HasSuffix(t.series, year) {
		return "", false
	}
	return t.render(t.series + " " + year), true
}

// TrackerText is the release part of the tracker title as the tracker wrote it,
// behind the same series and episodes. Comparing how Sonarr reads the two shows
// whether the name lost something. Empty when the title has no such part.
func (t *Title) TrackerText() string {
	if strings.TrimSpace(t.evidence.tracker) == "" {
		return ""
	}
	return t.series + " " + t.Numbering.String() + " " + t.evidence.tracker
}

func (t *Title) render(series string) string {
	name, group := series+" "+t.Numbering.String(), ""
	if t.evidence.group != "" {
		group = "-" + t.evidence.group
	}
	// The tracker's words go last, because a group at their end is read only
	// there. When the name gets too long, the torrent's own words go first.
	room := maxLength - len(name) - len(group)
	fit := func(words []string) string {
		var b strings.Builder
		for _, w := range words {
			if room < len(w)+1 {
				break
			}
			room -= len(w) + 1
			b.WriteString(" " + w)
		}
		return b.String()
	}
	added, body := fit(t.evidence.added), fit(t.evidence.body)
	name += added + fit(t.evidence.extra) + body
	if !strings.HasSuffix(name, group) {
		name += group
	}
	return name
}
