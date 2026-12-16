package sonarr

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/crypto"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/releasetitle"
)

type fakeTitleInstances struct {
	inst *domain.SonarrInstance
	err  error
}

func (f fakeTitleInstances) Get(context.Context, *crypto.MasterKey, uuid.UUID) (*domain.SonarrInstance, error) {
	return f.inst, f.err
}

func TestTitler_ReleaseTitle(t *testing.T) {
	match := ParseResult{Series: testSeries(7, 700, "TEST Show"), Episode: &ParsedEpisode{SeasonNumber: 4, EpisodeNumbers: []int{1, 2}}}
	other := match
	other.Series = testSeries(9, 900, "TEST Show")
	fewer := match
	fewer.Episode = &ParsedEpisode{SeasonNumber: 4, EpisodeNumbers: []int{1}}
	const plain = "TEST Show S04E01-E02 1080p"

	type setup struct {
		off        bool
		disabled   bool
		seriesType string
		noClient   bool
		files      []string
		// answers maps a title to Sonarr's reading; others read as unknown.
		answers map[string]ParseResult
		status  int
	}
	cases := map[string]struct {
		setup
		title, result string
	}{
		"on":                          {setup{answers: map[string]ParseResult{plain: match}}, plain, TitleSet},
		"off":                         {setup{off: true}, "", ""},
		"instance is paused":          {setup{disabled: true}, "", ""},
		"client cannot name":          {setup{noClient: true}, "", TitleNoClient},
		"anime numbering":             {setup{seriesType: "anime"}, "", TitleNumbering},
		"no episode tokens":           {setup{files: []string{"01.mkv"}}, "", TitleNoEpisodes},
		"sonarr knows no such name":   {setup{}, "", TitleMismatch},
		"sonarr means another show":   {setup{answers: map[string]ParseResult{plain: other}}, "", TitleMismatch},
		"sonarr reads fewer episodes": {setup{answers: map[string]ParseResult{plain: fewer}}, "", TitleMismatch},
		"the year tells two shows apart": {setup{answers: map[string]ParseResult{
			plain: other, "TEST Show (1970) S04E01-E02 1080p": match,
		}}, "TEST Show (1970) S04E01-E02 1080p", TitleSet},
		"sonarr is down": {setup{status: 500}, "", TitleError},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.status != 0 {
					w.WriteHeader(tc.status)
					return
				}
				_ = json.NewEncoder(w).Encode(tc.answers[r.URL.Query().Get("title")])
			}))
			defer srv.Close()
			topicID := uuid.New()
			series := domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "standard"}
			if tc.seriesType != "" {
				series.Type = tc.seriesType
			}
			links := &fakeLinks{rows: map[uuid.UUID]*domain.SonarrLink{topicID: {TopicID: topicID, Series: series, NormalizeTitle: !tc.off}}}
			inst := &domain.SonarrInstance{Enabled: !tc.disabled, URL: srv.URL, APIKey: "TEST-key"}
			names := tc.files
			if names == nil {
				names = []string{"TEST.S04E01.mkv", "TEST.S04E02.mkv"}
			}
			var files []domain.TorrentFile
			for _, n := range names {
				files = append(files, domain.TorrentFile{Path: n, Size: 1})
			}

			got := NewTitler(zerolog.Nop(), nil, links, fakeTitleInstances{inst: inst}).ReleaseTitle(context.Background(),
				TitleRequest{TopicID: topicID, TrackerTitle: "Тест [1080p]", Files: files, ClientCanName: !tc.noClient})
			if got.Title != tc.title || got.Result != tc.result {
				t.Errorf("got %+v, want title %q result %q", got, tc.title, tc.result)
			}
			// The user is told about every outcome except "off".
			if (got.Note == "") != (tc.result == "") {
				t.Errorf("note = %q for result %q", got.Note, tc.result)
			}
			if strings.Contains(got.Note, "TEST-key") || strings.Contains(got.Note, srv.URL) {
				t.Errorf("note leaks the instance: %q", got.Note)
			}
		})
	}
}

// Sonarr cannot read a gap, so the user hears that a warning may stay.
func TestTitler_TellsAboutGaps(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(ParseResult{
			Series: testSeries(7, 700, "TEST Show"), Episode: &ParsedEpisode{SeasonNumber: 4, EpisodeNumbers: []int{1, 2, 3}},
		})
	}))
	defer srv.Close()
	id := uuid.New()
	links := &fakeLinks{rows: map[uuid.UUID]*domain.SonarrLink{id: {
		TopicID: id, Series: domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Type: "standard"}, NormalizeTitle: true,
	}}}
	inst := &domain.SonarrInstance{Enabled: true, URL: srv.URL}
	got := NewTitler(zerolog.Nop(), nil, links, fakeTitleInstances{inst: inst}).ReleaseTitle(context.Background(), TitleRequest{
		TopicID: id, ClientCanName: true, Files: []domain.TorrentFile{{Path: "S04E01.mkv"}, {Path: "S04E03.mkv"}},
	})
	if got.Title != "TEST Show S04E01-E03" || !strings.Contains(got.Note, "not in the torrent") {
		t.Errorf("got %+v, want the range and a note about the gap", got)
	}
}

func TestTitler_NoLinkOrNoDatabaseKeepsTheName(t *testing.T) {
	id := uuid.New()
	linked := &fakeLinks{rows: map[uuid.UUID]*domain.SonarrLink{id: {TopicID: id, NormalizeTitle: true}}}
	cases := map[string]struct {
		links  titleLinks
		result string
	}{
		"no link":              {&fakeLinks{}, ""},
		"instance read failed": {linked, TitleError},
	}
	for name, tc := range cases {
		titler := NewTitler(zerolog.Nop(), nil, tc.links, fakeTitleInstances{err: errors.New("db down")})
		if got := titler.ReleaseTitle(context.Background(), TitleRequest{TopicID: id}); got.Title != "" || got.Result != tc.result {
			t.Errorf("%s: got %+v, want result %q", name, got, tc.result)
		}
	}
}

func TestParseResult_MatchesWholeSeason(t *testing.T) {
	p := ParseResult{Series: testSeries(7, 700, "TEST Show"), Episode: &ParsedEpisode{SeasonNumber: 4, FullSeason: true}}
	n := numberingOf(t, "S04 1080p")
	if !p.matches(700, n) {
		t.Error("a whole season read as a whole season must match")
	}
	p.Episode.FullSeason = false
	if p.matches(700, n) || (&ParseResult{}).matches(700, n) {
		t.Error("a partial or empty reading must not match")
	}
}

func numberingOf(t *testing.T, title string) releasetitle.Numbering {
	t.Helper()
	built, err := releasetitle.Build(releasetitle.Input{TrackerTitle: title})
	if err != nil {
		t.Fatal(err)
	}
	return built.Numbering
}
