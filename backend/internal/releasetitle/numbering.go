package releasetitle

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// ErrNoNumbering means no explicit season or episode token was found, or the
// tokens contradict each other. Nothing is guessed from other numbers.
var ErrNoNumbering = errors.New("no clear season and episode numbers")

// Numbering is what a torrent contains. FirstEpisode and LastEpisode are 0
// for whole seasons; FirstSeason and LastSeason differ only then.
type Numbering struct {
	FirstSeason, LastSeason   int
	FirstEpisode, LastEpisode int
	// Gaps reports episodes inside the range that the files do not have.
	// Sonarr reads every spelling of "E01 and E03" as E01 to E03, so a title
	// cannot leave them out. It imports the files that exist and keeps its
	// queue entry with a warning (measured on Sonarr 4.0.17).
	Gaps bool
}

// WholeSeasons reports a title without an episode range.
func (n Numbering) WholeSeasons() bool { return n.LastEpisode == 0 }

func (n Numbering) String() string {
	switch {
	case n.FirstSeason != n.LastSeason:
		return fmt.Sprintf("S%02d-S%02d", n.FirstSeason, n.LastSeason)
	case n.WholeSeasons():
		return fmt.Sprintf("S%02d", n.FirstSeason)
	case n.FirstEpisode != n.LastEpisode:
		return fmt.Sprintf("S%02dE%02d-E%02d", n.FirstSeason, n.FirstEpisode, n.LastEpisode)
	}
	return fmt.Sprintf("S%02dE%02d", n.FirstSeason, n.FirstEpisode)
}

// Go's \b knows ASCII only, so every token is delimited by "not a letter or a
// digit" in any script.
const (
	wordStart = `(?i)(?:^|[^\pL\pN])`
	wordEnd   = `(?:$|[^\pL\pN])`
	// What can follow the first episode of a file: E02, -E03, -S04E03, -03.
	lastEpisode = `((?:[ ._+&,-]*(?:S\d{1,3}[ ._-]*)?E\d{1,3})*(?:-\d{2})?)(?:v\d)?`
)

var (
	// S04E01, S04.E01, S04E01E02, S04E01-E02, S04E01-02, S04E01v2.
	seasonEpisodeRe = regexp.MustCompile(wordStart + `S(\d{1,3})[ ._-]*E(\d{1,3})` + lastEpisode + wordEnd)
	moreEpisodesRe  = regexp.MustCompile(`(?i)[E-](\d{1,3})`)
	moreSeasonsRe   = regexp.MustCompile(`(?i)S(\d{1,3})`)
	// 4x01, 4x01-02, 4x01-4x02. Two digits for the episode: "2x2" is a TV
	// channel.
	crossRe = regexp.MustCompile(wordStart + `(\d{1,2})x(\d{2})(?:-(?:(\d{1,2})x)?(\d{2}))?` + wordEnd)
	// E01 alone, which needs a season from the folder or the title.
	episodeRe = regexp.MustCompile(wordStart + `E(\d{1,3})` + lastEpisode + wordEnd)
	// A season without an episode: 4 сезон, 4-й сезон, 1-3 сезоны; S04,
	// S01-S03; Season 4, Сезон: 4, Сезон 1-3. The [s04e01-12] form gives its
	// season. Each match is blanked out before the next pattern runs, or "4
	// сезон: 1-5 серии" would also read as seasons 1 to 5.
	seasonRes = []*regexp.Regexp{
		regexp.MustCompile(wordStart + `(\d{1,2})(?:\s*-\s*(\d{1,2}))?(?:-?(?:й|ый|ой|ий))?\s+сезоны?` + wordEnd),
		regexp.MustCompile(wordStart + `S(\d{1,2})(?:\s*-\s*S(\d{1,2}))?(?:E\d{1,3})?` + wordEnd),
		regexp.MustCompile(wordStart + `(?:Seasons?|Сезоны?)[ :.№_]*(\d{1,2})(?:\s*-\s*(\d{1,2}))?` + wordEnd),
	}
)

var videoExt = []string{".mkv", ".mp4", ".avi", ".m4v", ".ts", ".m2ts", ".mov", ".wmv", ".webm", ".mpg", ".mpeg"}

// VideoFiles returns the paths of the video files in files.
func VideoFiles(files []domain.TorrentFile) []string {
	var out []string
	for _, f := range files {
		if slices.Contains(videoExt, strings.ToLower(path.Ext(f.Path))) {
			out = append(out, f.Path)
		}
	}
	return out
}

// NamedSample reports the word "sample" in a file's name or folders.
func NamedSample(file string) bool {
	words := strings.FieldsFunc(strings.ToLower(file), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return slices.Contains(words, "sample") || slices.Contains(words, "samples")
}

// number is strconv.Atoi for a string a pattern already limited to digits.
func number(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// seasonsIn returns the distinct seasons a text names, sorted.
func seasonsIn(text string) []int {
	var out []int
	for _, re := range seasonRes {
		for {
			m := re.FindStringSubmatchIndex(text)
			if m == nil {
				break
			}
			first := number(text[m[2]:m[3]])
			last := first
			if m[4] >= 0 {
				last = number(text[m[4]:m[5]])
			}
			for s := first; s <= last; s++ {
				out = append(out, s)
			}
			text = text[:m[0]] + strings.Repeat(" ", m[1]-m[0]) + text[m[1]:]
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// folderSeason is the one season the file's folders name, innermost first.
func folderSeason(file string) (int, bool) {
	for dir := path.Dir(file); dir != "." && dir != "/"; dir = path.Dir(dir) {
		if s := seasonsIn(path.Base(dir)); len(s) == 1 {
			return s[0], true
		}
	}
	return 0, false
}

// FileEpisodes reads which episodes one video file holds. ok is false when its
// name has no episode token, or one whose season is not clear. The title is
// used only for the season of a file named "E01".
func FileEpisodes(file, title string) (season int, episodes []int, ok bool) {
	season, episodes, err := fileEpisodes(file, seasonsIn(title))
	return season, episodes, err == nil && len(episodes) > 0
}

// episodeRange returns all episodes from the first to the last one named.
// Sonarr reads "E01-E03" and "E01E03" alike as three episodes. Numbers that do
// not go up, or another season, are not a range.
func episodeRange(season, first int, rest string) ([]int, error) {
	for _, s := range moreSeasonsRe.FindAllStringSubmatch(rest, -1) {
		if number(s[1]) != season {
			return nil, ErrNoNumbering
		}
	}
	out := []int{first}
	for _, m := range moreEpisodesRe.FindAllStringSubmatch(rest, -1) {
		next, last := number(m[1]), out[len(out)-1]
		if next <= last {
			return nil, ErrNoNumbering
		}
		for e := last + 1; e <= next; e++ {
			out = append(out, e)
		}
	}
	return out, nil
}

// fileEpisodes returns no episodes for a name without a token, and
// ErrNoNumbering for a token without a season or with an unclear range.
func fileEpisodes(file string, titleSeasons []int) (season int, episodes []int, err error) {
	name := strings.TrimSuffix(path.Base(file), path.Ext(file))
	if m := seasonEpisodeRe.FindStringSubmatch(name); m != nil {
		episodes, err = episodeRange(number(m[1]), number(m[2]), m[3])
		return number(m[1]), episodes, err
	}
	if m := crossRe.FindStringSubmatch(name); m != nil {
		rest := ""
		if m[4] != "" {
			rest = "E" + m[4]
		}
		if m[3] != "" {
			rest = "S" + m[3] + rest
		}
		episodes, err = episodeRange(number(m[1]), number(m[2]), rest)
		return number(m[1]), episodes, err
	}
	m := episodeRe.FindStringSubmatch(name)
	if m == nil {
		return 0, nil, nil // an extra, or a name Sonarr cannot read either
	}
	season, ok := folderSeason(file)
	if !ok && len(titleSeasons) == 1 {
		season, ok = titleSeasons[0], true
	}
	if !ok {
		return 0, nil, ErrNoNumbering
	}
	episodes, err = episodeRange(season, number(m[1]), m[2])
	return season, episodes, err
}

// readNumbering takes the numbering from the video files' names. The title is
// used only for what they leave open: the season of files named "E01", and
// the season when there is no file list at all. Known files without a token
// stay unclear: naming them a whole season would promise what nobody checked.
func readNumbering(videos []string, filesKnown bool, title string) (Numbering, error) {
	titleSeasons := seasonsIn(title)
	episodes := map[int][]int{} // season → episodes
	for _, file := range videos {
		season, found, err := fileEpisodes(file, titleSeasons)
		if err != nil {
			return Numbering{}, err
		}
		if len(found) > 0 {
			episodes[season] = append(episodes[season], found...)
		}
	}
	if len(episodes) > 1 {
		delete(episodes, 0) // specials that come with a regular season
	}

	switch len(episodes) {
	case 0:
		if filesKnown {
			return Numbering{}, ErrNoNumbering
		}
		return wholeSeasons(titleSeasons)
	case 1:
		for season, list := range episodes {
			slices.Sort(list)
			list = slices.Compact(list)
			first, last := list[0], list[len(list)-1]
			return Numbering{
				FirstSeason: season, LastSeason: season,
				FirstEpisode: first, LastEpisode: last, Gaps: last-first+1 != len(list),
			}.checked()
		}
	}
	seasons := make([]int, 0, len(episodes))
	for season := range episodes {
		seasons = append(seasons, season)
	}
	slices.Sort(seasons)
	return wholeSeasons(seasons)
}

// checked refuses an "episode 0 only" range, which would read as a season.
func (n Numbering) checked() (Numbering, error) {
	if n.LastEpisode == 0 {
		return Numbering{}, ErrNoNumbering
	}
	return n, nil
}

// wholeSeasons accepts one season or a run without gaps: a title can only say
// "S01-S03", which would claim a season the torrent does not have.
func wholeSeasons(seasons []int) (Numbering, error) {
	if len(seasons) == 0 || seasons[len(seasons)-1]-seasons[0] != len(seasons)-1 {
		return Numbering{}, ErrNoNumbering
	}
	return Numbering{FirstSeason: seasons[0], LastSeason: seasons[len(seasons)-1]}, nil
}
