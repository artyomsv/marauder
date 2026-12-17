package sonarr

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/events"
)

// helpServer is a Sonarr with the series "TEST Show", season 4 with episodes
// 1 to 3, and one blocked download.
type helpServer struct {
	files   []ImportFile
	library map[int]int64 // episode → size of its library file
	quality string
	// rejections by file name, given when episodes are assigned.
	rejections  map[string]string
	commandDown bool

	imported []ImportAssignment
	requests int
}

func (s *helpServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	switch r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/v3/") {
	case "GET queue":
		answer(map[string]any{"totalRecords": 1, "records": []QueueItem{{
			DownloadID: "ABC", Title: "TEST torrent", TrackedDownloadState: "importBlocked", ErrorMessage: "TEST mismatch",
		}}})
	case "GET history":
		answer(map[string]any{"records": []HistoryRecord{}})
	case "GET series":
		show := testSeries(7, 700, "TEST Show")
		show.SeriesType = "standard"
		answer([]*Series{show})
	case "GET manualimport":
		s.requests++
		answer(s.files)
	case "GET parse":
		season, episodes, _ := strings.Cut(strings.Fields(r.URL.Query().Get("title"))[2], "E")
		last := map[string]int{"01": 1, "01-E02": 2, "01-E03": 3}[episodes]
		parsed := ParsedEpisode{Quality: json.RawMessage(s.quality), Languages: json.RawMessage(`[{"id":11}]`)}
		for n := 1; n <= last && season == "S04"; n++ {
			parsed.SeasonNumber, parsed.EpisodeNumbers = 4, append(parsed.EpisodeNumbers, n)
		}
		answer(ParseResult{Series: testSeries(7, 700, "TEST Show"), Episode: &parsed})
	case "GET episode":
		var out []SeriesEpisode
		for n := 1; n <= 3; n++ {
			e := SeriesEpisode{ID: 100 + n, SeasonNumber: 4, EpisodeNumber: n}
			if _, ok := s.library[n]; ok {
				e.EpisodeFileID = 200 + n
			}
			out = append(out, e)
		}
		answer(out)
	case "GET episodefile":
		out := []EpisodeFile{}
		for n, size := range s.library {
			out = append(out, EpisodeFile{ID: 200 + n, Size: size})
		}
		answer(out)
	case "POST manualimport":
		var in []ImportAssignment
		_ = json.NewDecoder(r.Body).Decode(&in)
		out := []ImportFile{}
		for _, a := range in {
			f := ImportFile{Path: a.Path}
			if reason := s.rejections[strings.TrimPrefix(a.Path, "/dl/")]; reason != "" {
				f.Rejections = []Rejection{{Reason: reason}}
			}
			out = append(out, f)
		}
		answer(out)
	case "POST command":
		if s.commandDown {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		var in struct {
			Name, ImportMode string
			Files            []ImportAssignment
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in.Name == "ManualImport" && in.ImportMode == "auto" {
			s.imported = append(s.imported, in.Files...)
		}
		answer(map[string]any{"id": 1})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func importFiles(names ...string) []ImportFile {
	var out []ImportFile
	for i, name := range names {
		out = append(out, ImportFile{ID: int64(i + 1), Path: "/dl/" + name, RelativePath: name, Size: 1000})
	}
	return out
}

func newHelpTest(t *testing.T, sonarr *helpServer, help bool) (*ImportWatcher, *fakeImportStore, *recordedEvents) {
	t.Helper()
	if sonarr.quality == "" {
		sonarr.quality = `{"quality":{"id":3}}`
	}
	srv := httptest.NewServer(sonarr)
	t.Cleanup(srv.Close)
	d := openImport(time.Minute)
	d.DisplayName = "TEST Сезон: 4 [1080p]"
	inst := baseInstance(srv.URL, d.UserID)
	inst.ImportHelp, d.InstanceID = help, inst.ID
	store, emitted := &fakeImportStore{open: []*domain.OpenImport{d}}, &recordedEvents{}
	return NewImportWatcher(zerolog.Nop(), nil, fakeLibraryInstances{list: []domain.SonarrInstance{inst}}, store, emitted, "http://test"), store, emitted
}

func TestImportHelp(t *testing.T) {
	const mismatch = "TEST mismatch"
	cases := map[string]struct {
		sonarr helpServer
		off    bool
		// imported are the episode ids Sonarr is asked to import.
		imported []int
		// detail is announced with a block; empty while there is hope.
		detail string
	}{
		"off":                 {sonarr: helpServer{files: importFiles("S04E01.mkv")}, off: true, detail: mismatch},
		"clear episodes":      {sonarr: helpServer{files: importFiles("S04E01.mkv", "S04E02.mkv")}, imported: []int{101, 102}},
		"season of the title": {sonarr: helpServer{files: importFiles("E01.mkv")}, imported: []int{101}},
		"an extra stays out":  {sonarr: helpServer{files: importFiles("S04E01.mkv", "sample.mkv")}, imported: []int{101}},
		"no clear episodes": {sonarr: helpServer{files: importFiles("04. Серия.mkv")},
			detail: mismatch + ". Import help: its seasons and episodes are not clear"},
		"two files for one episode": {sonarr: helpServer{files: importFiles("a/S04E01.mkv", "b/S04E01.mkv")},
			detail: mismatch + ". Import help: two files are S04E01"},
		"sonarr rejects one": {sonarr: helpServer{files: importFiles("S04E01.mkv", "S04E02.mkv"),
			rejections: map[string]string{"S04E01.mkv": "Not an upgrade"}}, imported: []int{102}},
		"sonarr rejects all": {sonarr: helpServer{files: importFiles("S04E01.mkv"),
			rejections: map[string]string{"S04E01.mkv": "Not an upgrade."}}, detail: mismatch + ". Import help: Not an upgrade"},
		"one is in the library": {sonarr: helpServer{files: importFiles("S04E01.mkv", "S04E02.mkv"),
			library: map[int]int64{1: 1000}}, imported: []int{102}},
		"another size in the library": {sonarr: helpServer{files: importFiles("S04E01.mkv"),
			library: map[int]int64{1: 999}}, imported: []int{101}},
		"all are in the library": {sonarr: helpServer{files: importFiles("S04E01.mkv"),
			library: map[int]int64{1: 1000}}, detail: mismatch + ". Import help: every file is in the library already"},
		"no quality": {sonarr: helpServer{files: importFiles("S04E01.mkv"), quality: `{"quality":{"id":0}}`},
			detail: mismatch + ". Import help: the release does not name its quality"},
		"a file with a range": {sonarr: helpServer{files: importFiles("S04E01-E03.mkv")}, imported: []int{101, 102, 103}},
		"no files":            {detail: mismatch + ". Import help: Sonarr finds no video files in the download"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			w, store, emitted := newHelpTest(t, &tc.sonarr, !tc.off)
			w.tick(context.Background())
			var ids []int
			for _, a := range tc.sonarr.imported {
				ids = append(ids, a.EpisodeIDs...)
				if a.SeriesID != 7 || a.SeasonNumber != 4 || a.DownloadID != "ABC" || string(a.Quality) != tc.sonarr.quality {
					t.Errorf("assignment = %+v", a)
				}
			}
			if !slices.Equal(ids, tc.imported) {
				t.Errorf("imported episodes %v, want %v", ids, tc.imported)
			}
			if got := store.open[0].Detail; got != tc.detail {
				t.Errorf("detail = %q, want %q", got, tc.detail)
			}
			if want := tc.detail != ""; (len(emitted.list) == 1) != want {
				t.Errorf("%d events, want an announcement = %v", len(emitted.list), want)
			}
		})
	}
}

// An accepted request that changes nothing must end, and a block is announced
// only after that.
func TestImportHelp_GivesUpAfterThreeTries(t *testing.T) {
	for name, sonarr := range map[string]*helpServer{
		"accepted without effect": {files: importFiles("S04E01.mkv")},
		"command fails":           {files: importFiles("S04E01.mkv"), commandDown: true},
	} {
		w, store, emitted := newHelpTest(t, sonarr, true)
		for range maxHelpTries {
			w.tick(context.Background())
		}
		if len(emitted.list) != 0 || store.open[0].State != domain.ImportPending {
			t.Errorf("%s: announced while there was hope: %+v", name, emitted.list)
		}
		for range 3 {
			w.tick(context.Background())
		}
		if sonarr.requests != maxHelpTries {
			t.Errorf("%s: %d attempts, want %d", name, sonarr.requests, maxHelpTries)
		}
		if len(emitted.list) != 1 || emitted.list[0].Type != events.ImportBlocked || !strings.Contains(emitted.list[0].Body, "Import help: ") {
			t.Errorf("%s: events = %+v, want one block that names the help", name, emitted.list)
		}
	}
}

// Slow requests must not keep normal results waiting, and waiting costs no
// attempt.
func TestImportHelp_WaitsWhenThePassIsLong(t *testing.T) {
	sonarr := &helpServer{files: importFiles("S04E01.mkv")}
	w, store, emitted := newHelpTest(t, sonarr, true)
	w.helpStart = 0
	w.tick(context.Background())
	if sonarr.requests != 0 || store.open[0].HelpTries != 0 || len(emitted.list) != 0 {
		t.Errorf("%d requests, %d tries, %d events, want none", sonarr.requests, store.open[0].HelpTries, len(emitted.list))
	}
}

// The user asked again while an attempt was running: the old refusal does not
// end the new watch.
func TestImportHelp_OldAttemptLeavesANewWatchAlone(t *testing.T) {
	w, store, emitted := newHelpTest(t, &helpServer{files: importFiles("04. Серия.mkv")}, true)
	store.reopened = true
	w.tick(context.Background())
	if store.open[0].State != domain.ImportPending || len(emitted.list) != 0 {
		t.Errorf("state %q, events %+v, want the new watch untouched", store.open[0].State, emitted.list)
	}
}

// The real file is imported and the sample is not, also when Sonarr does not
// know the series and so does not check for samples.
func TestImportHelp_LeavesSamplesOut(t *testing.T) {
	const real = "S04E01.1080p.mkv"
	for name, tc := range map[string]struct {
		files []string
		// reasons are Sonarr's rejections in its list, by file.
		reasons  map[string]string
		imported []string
	}{
		"marked by sonarr": {files: []string{real, "extra/S04E01.480p.mkv"},
			reasons: map[string]string{"extra/S04E01.480p.mkv": "Sample"}, imported: []string{real}},
		"series unknown, folder": {files: []string{"Sample/S04E01.480p.mkv", real},
			reasons: map[string]string{"Sample/S04E01.480p.mkv": "Unknown Series", real: "Unknown Series"}, imported: []string{real}},
		"series unknown, name": {files: []string{real, "S04E01.480p-sample.mkv"},
			reasons: map[string]string{"S04E01.480p-sample.mkv": "Unknown Series", real: "Unknown Series"}, imported: []string{real}},
		"a series called sample": {files: []string{"The.Sample.S04E01.mkv"}, imported: []string{"The.Sample.S04E01.mkv"}},
		"the word in an episode's title": {files: []string{"S04E01.mkv", "S04E02.Free.Sample.mkv"},
			imported: []string{"S04E01.mkv", "S04E02.Free.Sample.mkv"}},
		"a sample without a number": {files: []string{"sample.480p.mkv", real}, imported: []string{real}},
	} {
		t.Run(name, func(t *testing.T) {
			files := importFiles(tc.files...)
			for i := range files {
				if reason := tc.reasons[files[i].RelativePath]; reason != "" {
					files[i].Rejections = []Rejection{{Reason: reason}}
				}
			}
			sonarr := &helpServer{files: files}
			w, store, _ := newHelpTest(t, sonarr, true)
			// Without a quality in the title, the files' names decide it.
			store.open[0].DisplayName = "TEST Сезон: 4"
			w.tick(context.Background())
			var got []string
			for _, a := range sonarr.imported {
				got = append(got, strings.TrimPrefix(a.Path, "/dl/"))
			}
			if !slices.Equal(got, tc.imported) {
				t.Errorf("imported %v, want %v; note %q", got, tc.imported, store.open[0].HelpNote)
			}
		})
	}
}
