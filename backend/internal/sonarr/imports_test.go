package sonarr

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/events"
)

func openImport(completedAgo time.Duration) *domain.OpenImport {
	done := time.Now().Add(-completedAgo)
	return &domain.OpenImport{
		DeliveryID: uuid.New(), TopicID: uuid.New(), UserID: uuid.New(), Infohash: "abc", DisplayName: "TEST topic",
		DeliveredAt: done.Add(-time.Hour), Since: done, State: domain.ImportPending,
		SeriesTVDB: 700, SeriesTitle: "TEST Show",
	}
}

func importedRecord(tvdb, season, episode int, at time.Time) HistoryRecord {
	return HistoryRecord{
		EventType: "downloadFolderImported", DownloadID: "ABC", Date: at,
		Series: testSeries(7, tvdb, "TEST Show"), Episode: &Episode{SeasonNumber: season, EpisodeNumber: episode},
	}
}

func TestJudgeImport(t *testing.T) {
	now := time.Now()
	imported := []HistoryRecord{importedRecord(700, 5, 2, now), importedRecord(700, 5, 1, now), importedRecord(700, 5, 1, now)}
	blocked := &QueueItem{TrackedDownloadState: "importBlocked", TrackedDownloadStatus: "warning", StatusMessages: []StatusMessage{
		{Title: "TEST problem."}, {Title: "a.mkv", Messages: []string{"TEST file problem"}}, {Title: "b.mkv", Messages: []string{"TEST file problem"}},
	}}
	retrying := &QueueItem{TrackedDownloadState: "importPending", TrackedDownloadStatus: "warning", ErrorMessage: "TEST retry"}
	const reason = "TEST problem; TEST file problem"
	var many []HistoryRecord
	for i := range 20 {
		many = append(many, importedRecord(700, 1, i+1, now))
	}
	cases := map[string]struct {
		age     time.Duration
		entry   *QueueItem
		history []HistoryRecord
		state   domain.ImportState
		detail  string
		warning bool
	}{
		"still downloading":        {time.Minute, &QueueItem{TrackedDownloadState: "downloading"}, nil, "", "", false},
		"importing now":            {time.Minute, &QueueItem{TrackedDownloadState: "importing"}, imported, "", "", false},
		"imported":                 {time.Minute, nil, imported, domain.ImportImported, "S05E01, S05E02 to TEST Show", false},
		"imported many":            {time.Minute, nil, many, domain.ImportImported, "20 episodes to TEST Show", false},
		"imported with a warning":  {time.Minute, blocked, imported, domain.ImportImported, "S05E01, S05E02 to TEST Show. Sonarr keeps a warning: " + reason, false},
		"another series":           {time.Minute, nil, []HistoryRecord{importedRecord(900, 1, 1, now)}, domain.ImportImported, "S01E01 to TEST Show, but this topic is linked to TEST Show", true},
		"blocked":                  {time.Minute, blocked, nil, domain.ImportBlocked, reason, true},
		"a warning that may pass":  {time.Minute, retrying, nil, "", "", false},
		"a warning that stays":     {20 * time.Minute, retrying, nil, domain.ImportBlocked, "TEST retry", true},
		"blocked without a reason": {time.Minute, &QueueItem{TrackedDownloadState: "importBlocked"}, nil, domain.ImportBlocked, "no reason given", true},
		"removed from the queue": {time.Minute, nil, []HistoryRecord{{EventType: "downloadIgnored", Date: now}},
			domain.ImportBlocked, "the download was removed from Sonarr's queue", true},
		"failed": {time.Minute, nil, []HistoryRecord{{EventType: "downloadFailed", Date: now, Data: HistoryData{Message: "TEST failure"}}},
			domain.ImportBlocked, "TEST failure", true},
		"not seen yet":              {time.Minute, nil, nil, "", "", false},
		"never seen":                {2 * time.Hour, nil, nil, domain.ImportBlocked, "Sonarr does not see this download. Check that the topic's category is the one Sonarr watches", true},
		"import before this record": {time.Minute, nil, []HistoryRecord{importedRecord(700, 5, 1, now.Add(-24*time.Hour))}, "", "", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			want := importResult{state: tc.state, detail: tc.detail, warning: tc.warning}
			if got := judgeImport(openImport(tc.age), tc.entry, tc.history, now); got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

// Sonarr's text goes to notifiers, and a link can carry a passkey.
func TestCleanReason_HidesLinksAndIsShort(t *testing.T) {
	got := cleanReason("Failed to get https://tracker.invalid/dl?passkey=TEST-SECRET and magnet:?xt=urn:btih:TEST-SECRET now")
	if got != "Failed to get (link) and (link) now" {
		t.Errorf("got %q", got)
	}
	if got := []rune(cleanReason(strings.Repeat("я ", 400))); len(got) != maxReason {
		t.Errorf("length = %d, want %d", len(got), maxReason)
	}
}

// fakeImportStore keeps one state per delivery, like the repository.
type fakeImportStore struct {
	// reopened: the user began a new watch during the attempt.
	reopened bool
	open     []*domain.OpenImport
	checked  []uuid.UUID
	lost     bool
	err      error
}

func (f *fakeImportStore) ListOpenImports(context.Context, int) ([]*domain.OpenImport, error) {
	var out []*domain.OpenImport
	for _, d := range f.open {
		row := *d
		out = append(out, &row)
	}
	return out, f.err
}

func (f *fakeImportStore) SetImportResult(_ context.Context, id uuid.UUID, from, to domain.ImportState, detail string) (bool, error) {
	for _, d := range f.open {
		if d.DeliveryID == id && d.State == from && !f.lost {
			d.State, d.Detail = to, detail
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeImportStore) MarkImportChecked(_ context.Context, id uuid.UUID) error {
	f.checked = append(f.checked, id)
	return nil
}

func (f *fakeImportStore) SetImportHelp(_ context.Context, id uuid.UUID, since time.Time, tries int, note string) (bool, error) {
	for _, d := range f.open {
		if d.DeliveryID == id && d.Since.Equal(since) && !f.reopened {
			d.HelpTries, d.HelpNote = tries, note
			return true, nil
		}
	}
	return false, nil
}

type recordedEvents struct {
	list []events.Event
	// limited is set when an event came with a deadline of its own.
	limited bool
}

func (r *recordedEvents) Emit(ctx context.Context, ev events.Event) {
	_, r.limited = ctx.Deadline()
	r.list = append(r.list, ev)
}

// importServer answers queue and history; status is the HTTP status.
type importServer struct {
	status  int
	queue   []QueueItem
	history []HistoryRecord
	// historyStatus fails only the history when set.
	historyStatus int
}

func (s *importServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.historyStatus != 0 && r.URL.Path == "/api/v3/history" {
		w.WriteHeader(s.historyStatus)
		return
	}
	w.WriteHeader(s.status)
	if r.URL.Path == "/api/v3/queue" {
		_ = json.NewEncoder(w).Encode(map[string]any{"totalRecords": len(s.queue), "records": s.queue})
		return
	}
	if r.URL.Query().Get("downloadId") != "ABC" {
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"totalRecords": len(s.history), "records": s.history})
}

func newImportTest(t *testing.T, d *domain.OpenImport) (*ImportWatcher, *importServer, *fakeImportStore, *recordedEvents) {
	t.Helper()
	sonarr := &importServer{status: http.StatusOK}
	srv := httptest.NewServer(sonarr)
	t.Cleanup(srv.Close)
	inst := baseInstance(srv.URL, d.UserID)
	d.InstanceID = inst.ID
	store, emitted := &fakeImportStore{open: []*domain.OpenImport{d}}, &recordedEvents{}
	w := NewImportWatcher(zerolog.Nop(), nil, fakeLibraryInstances{list: []domain.SonarrInstance{inst}}, store, emitted, "http://test")
	return w, sonarr, store, emitted
}

func TestImportWatcher_AnnouncesEachChangeOnce(t *testing.T) {
	d := openImport(time.Minute)
	w, sonarr, store, emitted := newImportTest(t, d)
	tick := func(want int) {
		t.Helper()
		w.tick(context.Background())
		if len(emitted.list) != want {
			t.Fatalf("%d events, want %d: %+v", len(emitted.list), want, emitted.list)
		}
	}
	tick(0) // Sonarr has not seen it yet
	if len(store.checked) != 1 {
		t.Errorf("checked %d times, want 1", len(store.checked))
	}

	sonarr.queue = []QueueItem{{DownloadID: "ABC", TrackedDownloadState: "importBlocked", ErrorMessage: "TEST reason"}}
	tick(1)
	tick(1) // the same reason again
	sonarr.queue[0].ErrorMessage = "TEST other reason"
	tick(2)
	if got := store.open[0].Detail; got != "TEST other reason" || emitted.list[1].Type != events.ImportUpdated {
		t.Errorf("detail %q, event %+v; want the current reason for open pages only", got, emitted.list[1])
	}
	if emitted.limited {
		t.Error("the announcement runs on Sonarr's time limit and can be lost")
	}
	got := emitted.list[0]
	if got.Type != events.ImportBlocked || got.Severity != "warn" || got.Title != "TEST topic" ||
		got.Body != "Sonarr did not import the download: TEST reason" || *got.TopicID != d.TopicID || got.UserID != d.UserID {
		t.Errorf("blocked event = %+v", got)
	}

	sonarr.queue, sonarr.history = nil, []HistoryRecord{importedRecord(700, 5, 1, time.Now())}
	tick(3)
	if got := emitted.list[2]; got.Type != events.ImportCompleted || got.Severity != "info" || got.Body != "Sonarr imported S05E01 to TEST Show" {
		t.Errorf("imported event = %+v", got)
	}
}

func TestImportWatcher_StaysQuiet(t *testing.T) {
	for name, setup := range map[string]func(*importServer, *fakeImportStore){
		"sonarr is down":             func(s *importServer, _ *fakeImportStore) { s.status = http.StatusServiceUnavailable },
		"another process was faster": func(_ *importServer, f *fakeImportStore) { f.lost = true },
		"database is down":           func(_ *importServer, f *fakeImportStore) { f.err = errors.New("db down") },
	} {
		w, sonarr, store, emitted := newImportTest(t, openImport(2*time.Hour))
		sonarr.queue = []QueueItem{{DownloadID: "ABC", TrackedDownloadState: "importBlocked"}}
		setup(sonarr, store)
		w.tick(context.Background())
		if len(emitted.list) != 0 || store.open[0].State != domain.ImportPending {
			t.Errorf("%s: state %s, events %+v", name, store.open[0].State, emitted.list)
		}
	}
}

// Downloads that were not looked at must stay due, or the first ones in the
// line would use up the time on every look.
func TestImportWatcher_AFailureDelaysOnlyTheFailedOne(t *testing.T) {
	first := openImport(time.Minute)
	w, sonarr, store, _ := newImportTest(t, first)
	second := openImport(time.Minute)
	second.InstanceID = first.InstanceID
	store.open = append(store.open, second)
	sonarr.historyStatus = http.StatusServiceUnavailable
	w.tick(context.Background())
	if len(store.checked) != 1 || store.checked[0] != first.DeliveryID {
		t.Errorf("checked %v, want only %s", store.checked, first.DeliveryID)
	}
}
