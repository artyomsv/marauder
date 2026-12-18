package sonarr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/events"
)

func TestJudgeLibrary(t *testing.T) {
	seq := func(from, to int) []int {
		var out []int
		for i := from; i <= to; i++ {
			out = append(out, i)
		}
		return out
	}
	cases := map[string]struct {
		linked, present []int
		missing         int
		hold            string
	}{
		"all present":               {seq(1, 3), seq(1, 9), 0, ""},
		"one missing":               {seq(1, 3), seq(2, 9), 1, ""},
		"empty library":             {seq(1, 3), nil, 3, holdEmptyLibrary},
		"few links, all missing":    {seq(1, 4), seq(50, 60), 4, ""},
		"most links missing":        {seq(1, 9), seq(6, 60), 5, holdMassMissing},
		"exactly half missing":      {seq(1, 10), seq(6, 60), 5, ""},
		"no linked topics at all":   {nil, seq(1, 3), 0, ""},
		"no links, empty library":   {nil, nil, 0, holdEmptyLibrary},
		"all links missing, enough": {seq(1, 5), seq(50, 60), 5, holdMassMissing},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			missing, hold := judgeLibrary(tc.linked, tc.present)
			if missing != tc.missing || hold != tc.hold {
				t.Errorf("got %d, %q; want %d, %q", missing, hold, tc.missing, tc.hold)
			}
		})
	}
}

// fakeCleanupStore returns prepared answers and records what it was asked.
type fakeCleanupStore struct {
	linked   []int
	marked   []repo.MissingLink
	due      []repo.MissingLink
	returned []repo.MissingLink
	// changed makes the delete and the pause find nothing, as when the user
	// edited the link in between.
	changed bool
	present []int
	calls   []string
}

func (f *fakeCleanupStore) LinkedSeries(context.Context, uuid.UUID) ([]int, error) {
	return f.linked, nil
}

func (f *fakeCleanupStore) ClearReturned(_ context.Context, _ uuid.UUID, present []int) ([]repo.MissingLink, error) {
	f.calls = append(f.calls, "clear")
	var out []repo.MissingLink
	for _, m := range f.returned {
		if slices.Contains(present, m.TVDBID) {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *fakeCleanupStore) MarkMissing(_ context.Context, _ uuid.UUID, _ string, present []int) ([]repo.MissingLink, error) {
	f.calls = append(f.calls, "mark")
	f.present = present
	return f.marked, nil
}

func (f *fakeCleanupStore) ListDueForCleanup(context.Context, uuid.UUID, int) ([]repo.MissingLink, error) {
	return f.due, nil
}

func (f *fakeCleanupStore) act(call string, m repo.MissingLink) (*repo.MissingLink, error) {
	f.calls = append(f.calls, call)
	if f.changed {
		return nil, nil
	}
	return &m, nil
}

func (f *fakeCleanupStore) RemoveMissingTopic(_ context.Context, _ uuid.UUID, _ string, m repo.MissingLink) (*repo.MissingLink, error) {
	return f.act("remove", m)
}

func (f *fakeCleanupStore) PauseMissingTopic(_ context.Context, _ uuid.UUID, _ string, m repo.MissingLink) (*repo.MissingLink, error) {
	return f.act("pause", m)
}

type recordedAudit struct {
	actions []string
	details []map[string]any
}

func (r *recordedAudit) Generic(_ *uuid.UUID, action, _, _, _ string, details map[string]any) {
	r.actions = append(r.actions, action)
	r.details = append(r.details, details)
}

// librarySonarr answers the whole library, and lookups by TVDB id separately,
// so a test can let the two disagree.
type librarySonarr struct {
	status, lookupStatus int
	library, lookup      []Series
	requests             int
}

func (s *librarySonarr) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.requests++
	status, list := s.status, s.library
	if r.URL.Query().Get("tvdbId") != "" {
		status, list = s.lookupStatus, s.lookup
	}
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(list)
}

type cleanupRun struct {
	cleaner *Cleaner
	inst    domain.SonarrInstance
	events  *recordedEvents
	audit   *recordedAudit
}

func newCleanupRun(t *testing.T, sonarr *librarySonarr, store *fakeCleanupStore, action string) *cleanupRun {
	t.Helper()
	srv := httptest.NewServer(sonarr)
	t.Cleanup(srv.Close)
	inst := baseInstance(srv.URL, uuid.New())
	inst.CleanupMissing, inst.CleanupGraceDays, inst.CleanupAction = true, 7, action
	r := &cleanupRun{inst: inst, events: &recordedEvents{}, audit: &recordedAudit{}}
	r.cleaner = NewCleaner(zerolog.Nop(), nil, &fakeInstances{list: []domain.SonarrInstance{inst}}, fakeAdmin{},
		store, r.events, r.audit, "http://marauder.invalid", 5*time.Second)
	return r
}

func (r *cleanupRun) types() []events.Type {
	var out []events.Type
	for _, ev := range r.events.list {
		out = append(out, ev.Type)
	}
	return out
}

func missingLink(tvdb int) repo.MissingLink {
	since := time.Date(1970, 1, 1, 12, 0, 0, 0, time.UTC)
	notifier := uuid.New()
	return repo.MissingLink{
		TopicID: uuid.New(), UserID: uuid.New(), NotifierID: &notifier, DisplayName: "TEST topic",
		URL: "https://tracker.invalid/1", TopicStatus: domain.TopicStatusActive,
		TVDBID: tvdb, SeriesTitle: "TEST Show", MissingSince: &since,
	}
}

func TestCleaner_MarksAndAnnouncesAMissingSeries(t *testing.T) {
	m := missingLink(700)
	store := &fakeCleanupStore{linked: []int{100, 700}, marked: []repo.MissingLink{m}}
	// The second series has no title. It is still in the library.
	sonarr := &librarySonarr{library: []Series{*testSeries(1, 100, "TEST Other"), *testSeries(2, 300, "")}}
	run := newCleanupRun(t, sonarr, store, domain.SonarrCleanupDelete)
	run.cleaner.tick(context.Background(), time.Now())

	if !slices.Equal(store.present, []int{100, 300}) {
		t.Errorf("present = %v, want also the series without a title", store.present)
	}
	if !slices.Equal(run.types(), []events.Type{events.SeriesMissing}) {
		t.Fatalf("events = %v", run.types())
	}
	ev := run.events.list[0]
	if ev.UserID != m.UserID || *ev.TopicID != m.TopicID || ev.NotifierID != m.NotifierID || ev.SourceURL != m.URL {
		t.Errorf("event does not go to the topic's owner and notifier: %+v", ev)
	}
	if !strings.Contains(ev.Body, "will be deleted after 1970-01-08") {
		t.Errorf("body = %q, want the action and the date", ev.Body)
	}
}

func TestCleaner_ErrorsChangeNothing(t *testing.T) {
	library := []Series{*testSeries(1, 100, "TEST Other")}
	cases := map[string]struct {
		sonarr *librarySonarr
		calls  []string
	}{
		"library fails": {&librarySonarr{status: http.StatusServiceUnavailable}, nil},
		"lookup fails":  {&librarySonarr{library: library, lookupStatus: http.StatusInternalServerError}, []string{"clear", "mark"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			store := &fakeCleanupStore{linked: []int{100, 700}, due: []repo.MissingLink{missingLink(700)}}
			run := newCleanupRun(t, tc.sonarr, store, domain.SonarrCleanupDelete)
			run.cleaner.tick(context.Background(), time.Now())
			if !slices.Equal(store.calls, tc.calls) || len(run.events.list) != 0 {
				t.Errorf("calls = %v, events = %v", store.calls, run.types())
			}
		})
	}
}

func TestCleaner_HoldChangesNothingAndIsAnnouncedOnce(t *testing.T) {
	store := &fakeCleanupStore{linked: []int{100}, due: []repo.MissingLink{missingLink(700)}}
	sonarr := &librarySonarr{}
	run := newCleanupRun(t, sonarr, store, domain.SonarrCleanupDelete)
	now := time.Now()
	run.cleaner.tick(context.Background(), now)
	run.cleaner.tick(context.Background(), now.Add(2*sweepEvery))
	if len(store.calls) != 0 {
		t.Errorf("a hold changed something: %v", store.calls)
	}
	if !slices.Equal(run.types(), []events.Type{events.CleanupHeld}) || run.events.list[0].UserID != *run.inst.OwnerUserID {
		t.Fatalf("events = %+v, want one hold for the instance's owner", run.events.list)
	}

	// A sweep that passes ends the hold, so the next one is announced again.
	store.due = nil
	sonarr.library = []Series{*testSeries(1, 100, "TEST Other")}
	run.cleaner.tick(context.Background(), now.Add(4*sweepEvery))
	sonarr.library = nil
	run.cleaner.tick(context.Background(), now.Add(6*sweepEvery))
	if len(run.events.list) != 2 {
		t.Errorf("events = %v, want a second hold", run.types())
	}
}

func TestCleaner_DueTopics(t *testing.T) {
	found := []Series{*testSeries(7, 700, "TEST Show")}
	cases := map[string]struct {
		action  string
		lookup  []Series
		changed bool
		call    string
		event   events.Type
		audit   string
	}{
		"deleted":                 {domain.SonarrCleanupDelete, nil, false, "remove", events.TopicRemoved, "topic_removed_series_missing"},
		"paused":                  {domain.SonarrCleanupPause, nil, false, "pause", events.TopicPaused, "topic_paused_series_missing"},
		"changed in the meantime": {domain.SonarrCleanupDelete, nil, true, "remove", "", ""},
		"the lookup finds it":     {domain.SonarrCleanupDelete, found, false, "clear", events.SeriesReturned, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			m := missingLink(700)
			store := &fakeCleanupStore{linked: []int{100, 700}, due: []repo.MissingLink{m}, returned: []repo.MissingLink{m}, changed: tc.changed}
			run := newCleanupRun(t, &librarySonarr{library: []Series{*testSeries(1, 100, "TEST Other")}, lookup: tc.lookup}, store, tc.action)
			run.cleaner.tick(context.Background(), time.Now())

			if want := []string{"clear", "mark", tc.call}; !slices.Equal(store.calls, want) {
				t.Errorf("calls = %v, want %v", store.calls, want)
			}
			var wantEvents []events.Type
			if tc.event != "" {
				wantEvents = []events.Type{tc.event}
			}
			if !slices.Equal(run.types(), wantEvents) {
				t.Fatalf("events = %v, want %v", run.types(), wantEvents)
			}
			if tc.event != "" && run.events.list[0].SourceURL != m.URL {
				t.Error("the message has no link to add the topic again")
			}
			if got := strings.Join(run.audit.actions, ","); got != tc.audit {
				t.Errorf("audit = %q, want %q", got, tc.audit)
			}
		})
	}
}

// The audit log outlives the topic and every admin can read it.
func TestCleaner_AuditHasNoSecretFromTheURL(t *testing.T) {
	m := missingLink(700)
	m.URL = "https://indexer.invalid/api?t=search&apikey=TEST-secret"
	store := &fakeCleanupStore{linked: []int{100, 700}, due: []repo.MissingLink{m}}
	run := newCleanupRun(t, &librarySonarr{library: []Series{*testSeries(1, 100, "TEST Other")}}, store, domain.SonarrCleanupDelete)
	run.cleaner.tick(context.Background(), time.Now())
	if len(run.audit.details) != 1 {
		t.Fatalf("audit entries = %d, want 1", len(run.audit.details))
	}
	if got := fmt.Sprint(run.audit.details[0]); strings.Contains(got, "TEST-secret") {
		t.Errorf("the audit entry has the apikey: %s", got)
	}
}

func TestCleaner_ReturnedSeriesOfAPausedTopicSaysSo(t *testing.T) {
	m := missingLink(100)
	m.TopicStatus = domain.TopicStatusPaused
	store := &fakeCleanupStore{linked: []int{100}, returned: []repo.MissingLink{m}}
	run := newCleanupRun(t, &librarySonarr{library: []Series{*testSeries(1, 100, "TEST Show")}}, store, domain.SonarrCleanupPause)
	run.cleaner.tick(context.Background(), time.Now())
	if len(run.events.list) != 1 || !strings.Contains(run.events.list[0].Body, "still paused") {
		t.Errorf("events = %+v", run.events.list)
	}
}

func TestCleaner_SweepsOnlyWhatIsDue(t *testing.T) {
	sonarr := &librarySonarr{library: []Series{*testSeries(1, 100, "TEST Other")}}
	run := newCleanupRun(t, sonarr, &fakeCleanupStore{}, domain.SonarrCleanupDelete)
	instances := &fakeInstances{list: []domain.SonarrInstance{run.inst}}
	run.cleaner.instances = instances
	now := time.Now()
	sweep := func(step string, at time.Time, want int) {
		t.Helper()
		before := sonarr.requests
		run.cleaner.tick(context.Background(), at)
		if got := sonarr.requests - before; got != want {
			t.Errorf("%s: %d requests, want %d", step, got, want)
		}
	}
	sweep("first", now, 1)
	sweep("too early", now.Add(cleanupTick), 0)
	sweep("an hour later", now.Add(sweepEvery), 1)
	for step, change := range map[string]func(*domain.SonarrInstance){
		"switched off": func(i *domain.SonarrInstance) { i.CleanupMissing = false },
		"disabled":     func(i *domain.SonarrInstance) { i.Enabled = false },
		"without key":  func(i *domain.SonarrInstance) { i.APIKey = "" },
	} {
		inst := run.inst
		change(&inst)
		instances.list = []domain.SonarrInstance{inst}
		sweep(step, now.Add(5*sweepEvery), 0)
	}
}

func TestInstanceOwner(t *testing.T) {
	owner, admin := uuid.New(), uuid.New()
	if got, err := instanceOwner(context.Background(), fakeAdmin{id: admin}, domain.SonarrInstance{OwnerUserID: &owner}); err != nil || got != owner {
		t.Errorf("configured owner = %v, %v", got, err)
	}
	if got, err := instanceOwner(context.Background(), fakeAdmin{id: admin}, domain.SonarrInstance{}); err != nil || got != admin {
		t.Errorf("fallback = %v, %v; want the first admin", got, err)
	}
	if _, err := instanceOwner(context.Background(), failingAdmin{}, domain.SonarrInstance{}); err == nil || errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want the lookup's error", err)
	}
}
