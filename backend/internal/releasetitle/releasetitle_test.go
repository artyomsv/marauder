package releasetitle

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

var show = domain.SonarrSeries{ID: 1, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "standard"}

func files(paths ...string) []domain.TorrentFile {
	var out []domain.TorrentFile
	for _, p := range paths {
		out = append(out, domain.TorrentFile{Path: p, Size: 1})
	}
	return out
}

func TestBuild_Names(t *testing.T) {
	cases := map[string]struct {
		title, torrent string
		files          []domain.TorrentFile
		want           string
	}{
		// The season's release year and the episode count in the tracker title
		// must not reach the name.
		"localized forum title": {
			"Тест / TEST Show / Сезон: 4 / Серии: 1-2 из 6 (Имя Фамилия) [2024, Великобритания, WEB-DL 1080p] MVO (LostFilm) + Original",
			"Тест (Сезон 4)", files("TEST.Show.S04E01.mkv", "TEST.Show.S04E02.mkv"),
			"TEST Show S04E01-E02 WEB-DL 1080p Russian MVO LostFilm",
		},
		"an added episode extends the range by itself": {
			"Тест / TEST Show / Сезон: 4 / Серии: 1-2 из 6 [2024, WEB-DL 1080p] MVO",
			"", files("TEST.Show.S04E01.mkv", "TEST.Show.S04E02.mkv", "TEST.Show.S04E03.mkv"),
			"TEST Show S04E01-E03 WEB-DL 1080p Russian MVO",
		},
		"per-episode tracker: evidence from the file name": {
			"Тест (TEST Show)", "TEST.Show.S03E01.1080p.rus.LostFilm.TV.mkv", files("TEST.Show.S03E01.1080p.rus.LostFilm.TV.mkv"),
			"TEST Show S03E01 1080p Russian",
		},
		"scene name keeps its group": {
			"TEST Show S01E12 1080p AMZN WEB-DL DDP5.1 H.264-MARAUDER", "", files("TEST.Show.S01E12.1080p.AMZN.WEB-DL.DDP5.1.H.264-MARAUDER.mkv"),
			"TEST Show S01E12 WEB-DL 1080p AMZN H264 DDP5.1-MARAUDER",
		},
		"hdr, remux and version markers are kept": {
			"TEST Show S01 REPACK UHD BDRemux 2160p HEVC HDR10 Dolby Vision TrueHD Atmos 7.1 Dub (Студия) + Eng", "", files("S01E01.mkv"),
			"TEST Show S01E01 REPACK BDRemux 2160p HDR10 DV HEVC TrueHD Atmos 7.1 Russian English Dub Студия",
		},
		"subtitle languages are not audio languages": {
			"TEST Show S01 [BDRip 1080p] Dub, MVO Ukr + Sub (Rus, Eng) + Original", "", files("S01E01.mkv"),
			"TEST Show S01E01 BDRip 1080p Ukrainian Dub MVO Subs",
		},
		"each track keeps its language": {
			"TEST Show S01 [BDRemux 1080p] Dub (А, Б) + 3х MVO + Dub, MVO, DVO Ukr + Sub (Rus, Ukr, Eng etc.) + Original Eng", "", files("S01E01.mkv"),
			"TEST Show S01E01 BDRemux 1080p Russian Ukrainian English Dub MVO DVO А Б Subs",
		},
		"WEB-DLRip is a WEBRip": {
			"TEST Show [s01e01-12] [WEB-DLRip] [1080p]", "", files("e01.mkv"),
			"TEST Show S01E01 WEBRip 1080p",
		},
		"season from the folder": {
			"TEST Show WEB-DL 720p", "", files("Season 2/E01.mkv", "Season 2/E02.mkv"),
			"TEST Show S02E01-E02 WEB-DL 720p",
		},
		"several seasons": {
			"TEST Show WEB-DL 720p", "", files("S01/TEST.S01E01.mkv", "S02/TEST.S02E01.mkv"),
			"TEST Show S01-S02 WEB-DL 720p",
		},
		"specials next to a season": {
			"TEST Show WEB-DL 720p", "", files("S00E01.mkv", "S02E03.mkv"),
			"TEST Show S02E03 WEB-DL 720p",
		},
		"magnet: the season from the title": {
			"Тест / TEST Show (4 сезон: 1-5 серии из 10) WEB-DL 1080p", "", nil,
			"TEST Show S04 WEB-DL 1080p",
		},
		"double episode and 1x01": {
			"TEST Show HDTVRip 720p", "", files("TEST 1x01.mkv", "TEST S01E02E03.mkv"),
			"TEST Show S01E01-E03 HDTV 720p",
		},
		"quality left open by the title comes from the files": {
			"TEST Show S01 WEB-DL 1080p / 720p", "", files("TEST.S01E01.720p.mkv"),
			"TEST Show S01E01 WEB-DL 720p",
		},
		"second version of every file": {
			"TEST Show 1080p", "", files("TEST S01E01v2.mkv", "TEST S01E02v2.mkv"),
			"TEST Show S01E01-E02 [v2] 1080p",
		},
		"a file that is no episode is ignored": {
			"TEST Show 1080p", "", files("TEST S01E01.mkv", "Making of.mkv", "cover.jpg"),
			"TEST Show S01E01 1080p",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := Build(Input{Series: show, TrackerTitle: tc.title, TorrentName: tc.torrent, Files: tc.files})
			if err != nil {
				t.Fatal(err)
			}
			if got.String() != tc.want {
				t.Errorf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestBuild_Ambiguous(t *testing.T) {
	cases := map[string]struct {
		title string
		files []domain.TorrentFile
		want  error
	}{
		"bare numbers are not episodes":      {"TEST Show 1080p", files("01. Серия.mkv", "02. Серия.mkv"), ErrNoNumbering},
		"episode count without a season":     {"TEST Show / Серии: 1-5 из 10 [2024]", nil, ErrNoNumbering},
		"unclear files next to a season":     {"TEST Show / Сезон: 4 [1080p]", files("04. Серия.mkv"), ErrNoNumbering},
		"E01 with two seasons in the title":  {"TEST Show S01-S02", files("E01.mkv"), ErrNoNumbering},
		"seasons with a gap":                 {"TEST Show", files("S01E01.mkv", "S03E01.mkv"), ErrNoNumbering},
		"channel 2x2 is not season 2":        {"TEST Show MVO (2x2)", nil, ErrNoNumbering},
		"picture size is not an episode":     {"TEST Show", files("TEST 1920x1080.mkv"), ErrNoNumbering},
		"a word that starts with Sub":        {"The Substance", nil, ErrNoNumbering},
		"two sources and no file to tell":    {"TEST Show S01 WEB-DL / HDTV", files("S01E01.mkv"), ErrMixedQuality},
		"two resolutions, files say nothing": {"TEST Show S01 1080p, 720p", files("S01E01.mkv"), ErrMixedQuality},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := Build(Input{Series: show, TrackerTitle: tc.title, Files: tc.files})
			if !errors.Is(err, tc.want) {
				t.Errorf("got %v, %v; want error %v", got, err, tc.want)
			}
		})
	}
}

// Feeding a built name back gives the same name.
func TestBuild_IsStable(t *testing.T) {
	in := Input{Series: show, TrackerTitle: "TEST Show S01 REPACK WEB-DL 1080p HDR HEVC DDP5.1 MVO (Студия)", Files: files("S01E01.mkv", "S01E02.mkv")}
	first, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	in.TrackerTitle = first.String()
	second, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	// Only the studio is lost: it was marked by its brackets.
	if want := strings.TrimSuffix(first.String(), " Студия"); second.String() != want {
		t.Errorf("second = %q, want %q", second, want)
	}
}

func TestBuild_Gaps(t *testing.T) {
	for name, tc := range map[string]struct {
		files []domain.TorrentFile
		gaps  bool
	}{
		"missing episode":         {files("S01E01.mkv", "S01E03.mkv"), true},
		"double episode fills it": {files("S01E01E02.mkv", "S01E03.mkv"), false},
		"same episode twice":      {files("a/S01E01.mkv", "b/S01E01.mkv", "S01E03.mkv"), true},
	} {
		got, err := Build(Input{Series: show, TrackerTitle: "1080p", Files: tc.files})
		if err != nil {
			t.Fatal(err)
		}
		if got.Numbering.Gaps != tc.gaps || got.Numbering.String() != "S01E01-E03" {
			t.Errorf("%s: %+v, want gaps = %v", name, got.Numbering, tc.gaps)
		}
	}
}

func TestTitle_WithYear(t *testing.T) {
	build := func(s domain.SonarrSeries) *Title {
		got, err := Build(Input{Series: s, TrackerTitle: "S01 1080p"})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got, ok := build(show).WithYear(); !ok || got != "TEST Show (1970) S01 1080p" {
		t.Errorf("got %q, %v", got, ok)
	}
	for _, s := range []domain.SonarrSeries{{Title: "TEST Show"}, {Title: "TEST Show (1970)", Year: 1970}} {
		if got, ok := build(s).WithYear(); ok {
			t.Errorf("%+v: got %q, want no year variant", s, got)
		}
	}
}

func TestTitle_LongStudiosAreCut(t *testing.T) {
	title := "TEST Show S01 1080p" + strings.Repeat(" + MVO ("+strings.Repeat("я", 30)+"), DVO ("+strings.Repeat("ж", 35)+")", 1) +
		" + VO (" + strings.Repeat("ю", 39) + ") + AVO (" + strings.Repeat("э", 38) + ")"
	got, err := Build(Input{Series: show, TrackerTitle: title, Files: files("TEST.S01E01-GRP.mkv")})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.String()) > maxLength || !strings.HasSuffix(got.String(), "-GRP") {
		t.Errorf("%d bytes: %q", len(got.String()), got)
	}
}

func TestFileEpisodes(t *testing.T) {
	for file, want := range map[string]struct {
		season   int
		episodes []int
	}{
		"TEST.S02E03.mkv":    {2, []int{3}},
		"TEST.S02E03E04.mkv": {2, []int{3, 4}},
		"TEST 2x05.mkv":      {2, []int{5}},
		"Season 3/E06.mkv":   {3, []int{6}},
		"E07.mkv":            {4, []int{7}}, // the season of the title
		"04. Серия.mkv":      {0, nil},
		"sample.mkv":         {0, nil},
		// A range holds the episodes between, too.
		"TEST.S01E01-E03.mkv":       {1, []int{1, 2, 3}},
		"TEST.S01E01-03.1080p.mkv":  {1, []int{1, 2, 3}},
		"TEST.S01E01-S01E03.mkv":    {1, []int{1, 2, 3}},
		"TEST.S01E01+E02.mkv":       {1, []int{1, 2}},
		"TEST 1x01-1x03.mkv":        {1, []int{1, 2, 3}},
		"TEST 1x01-03.mkv":          {1, []int{1, 2, 3}},
		"Season 1/E01-E03.mkv":      {1, []int{1, 2, 3}},
		"TEST.S01E01-1080p.mkv":     {1, []int{1}},
		"TEST.S01E01-10bit.mkv":     {1, []int{1}},
		"TEST.S01E01-TEST.x264.mkv": {1, []int{1}},
	} {
		season, episodes, ok := FileEpisodes(file, "TEST Сезон: 4")
		if season != want.season || !slices.Equal(episodes, want.episodes) || ok != (want.episodes != nil) {
			t.Errorf("%s: S%d %v %v, want %+v", file, season, episodes, ok, want)
		}
	}
	if _, _, ok := FileEpisodes("E07.mkv", "TEST"); ok {
		t.Error("an episode without a season must not be clear")
	}
	for _, file := range []string{"TEST.S01E09-S02E01.mkv", "TEST.S01E05-02.mkv", "TEST 1x09-2x10.mkv"} {
		if season, episodes, ok := FileEpisodes(file, "TEST"); ok {
			t.Errorf("%s: read as S%d %v, want unclear", file, season, episodes)
		}
	}
}
