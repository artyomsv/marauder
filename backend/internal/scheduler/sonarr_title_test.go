package scheduler

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
	"github.com/artyomsv/marauder/backend/internal/sonarr"
	"github.com/artyomsv/marauder/backend/internal/torrentmeta/torrentmetatest"
)

type fakeTitler struct {
	requests []sonarr.TitleRequest
	result   sonarr.TitleResult
}

func (f *fakeTitler) ReleaseTitle(_ context.Context, req sonarr.TitleRequest) sonarr.TitleResult {
	f.requests = append(f.requests, req)
	return f.result
}

// fakeNamingClient is a client with registry.WithTitle.
type fakeNamingClient struct{ fakeSelectingClient }

func (*fakeNamingClient) TitlesOnAdd() {}

func TestRunCheck_SonarrTitle(t *testing.T) {
	set := sonarr.TitleResult{Title: "TEST Show S01E01", Result: sonarr.TitleSet, Note: "TEST note"}
	cases := map[string]struct {
		result   sonarr.TitleResult
		canName  bool
		title    string
		wantNote bool
	}{
		"set":                {set, true, "TEST Show S01E01", true},
		"kept with a reason": {sonarr.TitleResult{Result: sonarr.TitleMismatch, Note: "TEST note"}, true, "", true},
		"feature off":        {sonarr.TitleResult{}, true, "", false},
		"client cannot name": {sonarr.TitleResult{Result: sonarr.TitleNoClient, Note: "TEST note"}, false, "", true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			tr := torrentTracker(torrentmetatest.Torrent("Тест", []domain.TorrentFile{{Path: "TEST.S01E01.mkv", Size: 5}}))
			tr.checks[0].check.DisplayName = "Тест [1080p]"
			f := newFixture(t, tr)
			named := &fakeNamingClient{fakeSelectingClient{fakeClientPlugin: fakeClientPlugin{name: "fakeclient"}}}
			opts := func() domain.AddOptions { return named.lastOpts }
			f.s.lookupClient = func(string) registry.Client { return named }
			if !tc.canName {
				f.s.lookupClient = func(string) registry.Client { return f.clientPlugin }
				opts = func() domain.AddOptions { return f.clientPlugin.lastOpts }
			}
			titler := &fakeTitler{result: tc.result}
			f.s.SetReleaseTitler(titler)

			f.s.runCheck(context.Background(), f.s.log, f.topic)

			want := sonarr.TitleRequest{
				TopicID: f.topic.ID, TrackerTitle: "Тест [1080p]", TorrentName: "Тест",
				Files: []domain.TorrentFile{{Path: "TEST.S01E01.mkv", Size: 5}}, ClientCanName: tc.canName,
			}
			if len(titler.requests) != 1 || !reflect.DeepEqual(titler.requests[0], want) {
				t.Errorf("requests = %+v, want %+v", titler.requests, want)
			}
			if opts().Title != tc.title {
				t.Errorf("added as %q, want %q", opts().Title, tc.title)
			}
			if got := strings.Contains(submittedBody(t, f), "TEST note"); got != tc.wantNote {
				t.Errorf("note in notification = %v, want %v", got, tc.wantNote)
			}
		})
	}
}

func TestNewFiles(t *testing.T) {
	a, b := domain.TorrentFile{Path: "a", Size: 1}, domain.TorrentFile{Path: "b", Size: 1}
	if got := newFiles([]domain.TorrentFile{a, b}, []domain.TorrentFile{a}); !reflect.DeepEqual(got, []domain.TorrentFile{b}) {
		t.Errorf("got %v, want only b", got)
	}
}
