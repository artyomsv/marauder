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
	ev, err := readEvidence(in.TrackerTitle, in.TorrentName, videos)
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

func (t *Title) render(series string) string {
	parts := append([]string{series, t.Numbering.String()}, t.evidence.parts...)
	name, group := strings.Join(parts, " "), ""
	if t.evidence.group != "" {
		group = "-" + t.evidence.group
	}
	// The studios are free text and the only part without a fixed size.
	for _, s := range t.evidence.studios {
		if len(name)+1+len(s)+len(group) > maxLength {
			break
		}
		name += " " + s
	}
	return name + group
}
