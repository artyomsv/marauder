package sonarr

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/domain"
)

// fakeLinks mimics repo.SonarrLinks in memory.
type fakeLinks struct {
	rows      map[uuid.UUID]*domain.SonarrLink
	unlinked  []repo.UnlinkedSonarrTopic
	createErr error
	validated []uuid.UUID
}

func (f *fakeLinks) Create(_ context.Context, l *domain.SonarrLink) (bool, error) {
	if f.createErr != nil {
		return false, f.createErr
	}
	if _, ok := f.rows[l.TopicID]; ok {
		return false, nil
	}
	if f.rows == nil {
		f.rows = map[uuid.UUID]*domain.SonarrLink{}
	}
	row := *l
	f.rows[l.TopicID] = &row
	return true, nil
}

func (f *fakeLinks) Get(_ context.Context, id uuid.UUID) (*domain.SonarrLink, error) {
	if l, ok := f.rows[id]; ok {
		return l, nil
	}
	return nil, repo.ErrNotFound
}

func (f *fakeLinks) RefreshSeries(_ context.Context, topicID, instanceID uuid.UUID, s domain.SonarrSeries) error {
	row := f.rows[topicID]
	if row.InstanceID == instanceID && row.Series.TVDBID == s.TVDBID {
		updated := *row
		updated.Series = s
		f.rows[topicID] = &updated
	}
	return nil
}

func (f *fakeLinks) MarkValidated(_ context.Context, topicID uuid.UUID) error {
	f.validated = append(f.validated, topicID)
	return nil
}

func (f *fakeLinks) ListStale(_ context.Context, instanceID uuid.UUID, before time.Time, _ int) ([]*domain.SonarrLink, error) {
	var out []*domain.SonarrLink
	for _, l := range f.rows {
		if l.InstanceID == instanceID && l.ValidatedAt.Before(before) {
			out = append(out, l)
		}
	}
	return out, nil
}

func (f *fakeLinks) ListUnlinked(_ context.Context, exclude []uuid.UUID, _ int) ([]repo.UnlinkedSonarrTopic, error) {
	var out []repo.UnlinkedSonarrTopic
	for _, u := range f.unlinked {
		if _, linked := f.rows[u.TopicID]; !linked && !slices.Contains(exclude, u.TopicID) {
			out = append(out, u)
		}
	}
	return out, nil
}

func testSeries(id, tvdb int, title string) *Series {
	return &Series{ID: id, TVDBID: tvdb, Title: title, Year: 1970, SeriesType: "anime"}
}

// pollGrabs runs one poll over the given grabs and returns the instance.
func pollGrabs(t *testing.T, links *fakeLinks, ts *fakeTopics, grabs ...HistoryRecord) domain.SonarrInstance {
	t.Helper()
	srv := historyServer(grabs)
	t.Cleanup(srv.Close)
	past := time.Now().Add(-time.Hour).UTC()
	inst := baseInstance(srv.URL, uuid.New())
	inst.LastSeenAt = &past
	newTestPoller(&fakeInstances{}, fakeAdmin{}, ts).WithLinks(links).pollOnce(context.Background(), inst)
	return inst
}

func TestPoller_NewTopicIsLinkedToTheGrabbedSeries(t *testing.T) {
	links, ts := &fakeLinks{}, &fakeTopics{}
	inst := pollGrabs(t, links, ts, HistoryRecord{
		ID: 1, Date: time.Now().UTC(), SourceTitle: "TEST grab", DownloadID: "ABC",
		Series: testSeries(7, 700, "TEST Show"), Data: HistoryData{NzbInfoURL: fakeURL},
	})

	if len(ts.created) != 1 {
		t.Fatalf("created %d topics, want 1", len(ts.created))
	}
	got := links.rows[ts.created[0].ID]
	if got == nil {
		t.Fatal("topic was not linked")
	}
	want := domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "anime"}
	if got.InstanceID != inst.ID || got.Series != want || got.GrabbedTitle != "TEST grab" || got.GrabbedDownloadID != "ABC" {
		t.Errorf("link = %+v", got)
	}
}

func TestPoller_NoLinkWithoutOneClearSeries(t *testing.T) {
	now := time.Now().UTC()
	grab := func(id int, s *Series) HistoryRecord {
		return HistoryRecord{ID: id, Date: now.Add(time.Duration(id) * time.Second), Series: s, Data: HistoryData{NzbInfoURL: fakeURL}}
	}
	cases := map[string][]HistoryRecord{
		"no series in the record": {grab(1, nil)},
		"series without tvdb id":  {grab(1, testSeries(7, 0, "TEST Show"))},
		"two series for one url":  {grab(1, testSeries(7, 700, "TEST A")), grab(2, testSeries(8, 800, "TEST B"))},
	}
	for name, grabs := range cases {
		t.Run(name, func(t *testing.T) {
			links, ts := &fakeLinks{}, &fakeTopics{}
			pollGrabs(t, links, ts, grabs...)
			if len(ts.created) != 1 {
				t.Errorf("created %d topics, want 1: a missing link must not cost the topic", len(ts.created))
			}
			if len(links.rows) != 0 {
				t.Errorf("linked anyway: %+v", links.rows)
			}
			// The marker keeps the backfill, which sees one hash and so one
			// series, from undoing the decision.
			marked := ts.created[0].Extra[domain.TopicExtraSonarrAmbiguous] == "true"
			if want := name == "two series for one url"; marked != want {
				t.Errorf("marked ambiguous = %v, want %v", marked, want)
			}
		})
	}
}

func TestPoller_LinkStoreFailureStillCreatesTheTopic(t *testing.T) {
	ts := &fakeTopics{}
	pollGrabs(t, &fakeLinks{createErr: errors.New("db down")}, ts, HistoryRecord{
		ID: 1, Date: time.Now().UTC(), Series: testSeries(7, 700, "TEST Show"), Data: HistoryData{NzbInfoURL: fakeURL},
	})
	if len(ts.created) != 1 {
		t.Errorf("created %d topics, want 1", len(ts.created))
	}
}

func TestPoller_GrabOfAnExistingTopic(t *testing.T) {
	linked := domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "anime"}
	cases := map[string]struct {
		source string
		marked bool
		before *domain.SonarrSeries
		grab   *Series
		want   *domain.SonarrSeries
	}{
		"sonarr topic without a link is linked": {"sonarr", false, nil, testSeries(7, 700, "TEST Show"), &linked},
		"topic added by hand is not linked":     {"", false, nil, testSeries(7, 700, "TEST Show"), nil},
		"ambiguous topic stays unlinked":        {"sonarr", true, nil, testSeries(7, 700, "TEST Show"), nil},
		"another series does not move the link": {"sonarr", false, &linked, testSeries(9, 900, "TEST Other"), &linked},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			id := uuid.New()
			links := &fakeLinks{rows: map[uuid.UUID]*domain.SonarrLink{}}
			if tc.before != nil {
				links.rows[id] = &domain.SonarrLink{TopicID: id, InstanceID: uuid.New(), Series: *tc.before, ValidatedAt: time.Now()}
			}
			extra := map[string]any{"source": tc.source}
			if tc.marked {
				extra[domain.TopicExtraSonarrAmbiguous] = "true"
			}
			ts := &fakeTopics{byURL: map[string]*domain.Topic{
				fakeURL: {ID: id, URL: fakeURL, Category: "tv-sonarr", Extra: extra},
			}}
			pollGrabs(t, links, ts, HistoryRecord{
				ID: 1, Date: time.Now().UTC(), Series: tc.grab, Data: HistoryData{NzbInfoURL: fakeURL},
			})
			got := links.rows[id]
			switch {
			case tc.want == nil && got != nil:
				t.Errorf("linked to %+v, want no link", got.Series)
			case tc.want != nil && (got == nil || got.Series != *tc.want):
				t.Errorf("link = %+v, want %+v", got, *tc.want)
			}
		})
	}
}

// seriesServer answers /series?tvdbId= with the given list and counts requests.
func seriesServer(t *testing.T, status int, list []Series) (*httptest.Server, *int32) {
	t.Helper()
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(list)
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func TestPoller_RevalidateLinks(t *testing.T) {
	old := domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "anime"}
	readded := old
	readded.ID = 42
	cases := map[string]struct {
		age           time.Duration
		status        int
		list          []Series
		want          domain.SonarrSeries
		wantValidated int
		wantHits      int32
	}{
		"added again under a new id":   {48 * time.Hour, 200, []Series{*testSeries(1, 100, "TEST Other"), *testSeries(42, 700, "TEST Show")}, readded, 0, 1},
		"gone keeps the link":          {48 * time.Hour, 200, nil, old, 1, 1},
		"no title keeps the link":      {48 * time.Hour, 200, []Series{*testSeries(42, 700, "")}, old, 1, 1},
		"sonarr error changes nothing": {48 * time.Hour, 500, nil, old, 0, 1},
		"fresh link is not looked up":  {time.Hour, 200, nil, old, 0, 0},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv, hits := seriesServer(t, tc.status, tc.list)
			inst := baseInstance(srv.URL, uuid.New())
			id := uuid.New()
			links := &fakeLinks{rows: map[uuid.UUID]*domain.SonarrLink{
				id: {TopicID: id, InstanceID: inst.ID, Series: old, ValidatedAt: time.Now().Add(-tc.age)},
			}}
			p := newTestPoller(&fakeInstances{}, fakeAdmin{}, &fakeTopics{}).WithLinks(links)
			p.revalidateLinks(context.Background(), inst, NewClient(srv.URL, "k", 5*time.Second), time.Now().Add(linkBudget))
			if got := links.rows[id].Series; got != tc.want {
				t.Errorf("series = %+v, want %+v", got, tc.want)
			}
			if len(links.validated) != tc.wantValidated || atomic.LoadInt32(hits) != tc.wantHits {
				t.Errorf("validated=%d hits=%d, want %d and %d", len(links.validated), *hits, tc.wantValidated, tc.wantHits)
			}
		})
	}
}

// grabsServer answers /history with the given grabs and counts requests.
func grabsServer(t *testing.T, status int, grabs ...HistoryRecord) (*httptest.Server, *int32) {
	t.Helper()
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		if got := r.URL.Query().Get("downloadId"); got != "ABC" {
			t.Errorf("downloadId = %q, want the uppercase infohash", got)
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"records": grabs})
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func TestPoller_LinkOlderTopics(t *testing.T) {
	grab := func(s *Series) HistoryRecord {
		return HistoryRecord{EventType: "grabbed", DownloadID: "ABC", Series: s}
	}
	owner := uuid.New()
	show := testSeries(7, 700, "TEST Show")
	cases := map[string]struct {
		servers  [][]HistoryRecord // one instance each
		statuses []int
		owner    uuid.UUID
		linked   bool
		decided  int
		wantHits int32 // over two ticks
	}{
		"one series":                   {[][]HistoryRecord{{grab(show), grab(show)}}, []int{200}, owner, true, 0, 1},
		"two series":                   {[][]HistoryRecord{{grab(show), grab(testSeries(8, 800, "TEST B"))}}, []int{200}, owner, false, 1, 1},
		"two instances":                {[][]HistoryRecord{{grab(show)}, {grab(show)}}, []int{200, 200}, owner, false, 1, 2},
		"one instance of two knows it": {[][]HistoryRecord{{}, {grab(show)}}, []int{200, 200}, owner, true, 0, 2},
		"no grab left":                 {[][]HistoryRecord{{}}, []int{200}, owner, false, 1, 1},
		"not a grab":                   {[][]HistoryRecord{{{EventType: "downloadFolderImported", DownloadID: "ABC", Series: show}}}, []int{200}, owner, false, 1, 1},
		"another user's topic":         {[][]HistoryRecord{{grab(show)}}, []int{200}, uuid.New(), false, 1, 0},
		// The first instance answered, but the second might disagree: no link,
		// and no second attempt before the pause is over.
		"one instance is down": {[][]HistoryRecord{{grab(show)}, {}}, []int{200, 500}, owner, false, 0, 2},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var instances []domain.SonarrInstance
			var counters []*int32
			for i, grabs := range tc.servers {
				srv, hits := grabsServer(t, tc.statuses[i], grabs...)
				instances = append(instances, baseInstance(srv.URL, owner))
				counters = append(counters, hits)
			}
			id := uuid.New()
			links := &fakeLinks{unlinked: []repo.UnlinkedSonarrTopic{{TopicID: id, UserID: tc.owner, Infohash: "abc", GrabbedTitle: "TEST grab"}}}
			p := newTestPoller(&fakeInstances{}, fakeAdmin{}, &fakeTopics{}).WithLinks(links)
			now := time.Now()
			p.linkOlderTopics(context.Background(), instances, now, time.Now().Add(linkBudget))
			p.linkOlderTopics(context.Background(), instances, now.Add(minPollInterval), time.Now().Add(linkBudget))

			if _, ok := links.rows[id]; ok != tc.linked {
				t.Errorf("linked = %v, want %v", ok, tc.linked)
			}
			if len(p.backfill.decided) != tc.decided {
				t.Errorf("decided = %d, want %d", len(p.backfill.decided), tc.decided)
			}
			var total int32
			for _, c := range counters {
				total += atomic.LoadInt32(c)
			}
			if total != tc.wantHits {
				t.Errorf("sonarr requests = %d, want %d", total, tc.wantHits)
			}
		})
	}
}

func TestPoller_LinkOlderTopics_NewInstanceStartsOver(t *testing.T) {
	owner, id := uuid.New(), uuid.New()
	empty, _ := grabsServer(t, http.StatusOK)
	knows, _ := grabsServer(t, http.StatusOK, HistoryRecord{EventType: "grabbed", DownloadID: "ABC", Series: testSeries(7, 700, "TEST Show")})
	first, second := baseInstance(empty.URL, owner), baseInstance(knows.URL, owner)
	links := &fakeLinks{unlinked: []repo.UnlinkedSonarrTopic{{TopicID: id, UserID: owner, Infohash: "abc"}}}
	p := newTestPoller(&fakeInstances{}, fakeAdmin{}, &fakeTopics{}).WithLinks(links)

	p.linkOlderTopics(context.Background(), []domain.SonarrInstance{first}, time.Now(), time.Now().Add(linkBudget))
	if len(links.rows) != 0 {
		t.Fatal("linked without a grab")
	}
	p.linkOlderTopics(context.Background(), []domain.SonarrInstance{first, second}, time.Now(), time.Now().Add(linkBudget))
	if links.rows[id] == nil || links.rows[id].InstanceID != second.ID {
		t.Errorf("link = %+v, want the new instance", links.rows[id])
	}
}

type failingAdmin struct{}

func (failingAdmin) GetInitialAdmin(context.Context) (*domain.User, error) {
	return nil, errors.New("db down")
}

// An instance whose owner cannot be read might belong to the topic's owner and
// disagree, so the other instance's answer alone proves nothing.
func TestPoller_LinkOlderTopics_UnknownOwnerDecidesNothing(t *testing.T) {
	owner, id := uuid.New(), uuid.New()
	srv, _ := grabsServer(t, http.StatusOK, HistoryRecord{EventType: "grabbed", DownloadID: "ABC", Series: testSeries(7, 700, "TEST Show")})
	known, ownerless := baseInstance(srv.URL, owner), baseInstance(srv.URL, owner)
	ownerless.OwnerUserID = nil
	links := &fakeLinks{unlinked: []repo.UnlinkedSonarrTopic{{TopicID: id, UserID: owner, Infohash: "abc"}}}
	p := newTestPoller(&fakeInstances{}, failingAdmin{}, &fakeTopics{}).WithLinks(links)

	now := time.Now()
	p.linkOlderTopics(context.Background(), []domain.SonarrInstance{known, ownerless}, now, time.Now().Add(linkBudget))
	if len(links.rows) != 0 || len(p.backfill.decided) != 0 || !p.backfill.notBefore.After(now) {
		t.Errorf("links=%v decided=%v notBefore=%v, want nothing decided and a retry", links.rows, p.backfill.decided, p.backfill.notBefore)
	}
}

// One tick does the whole job: the due instance is polled, its stale link is
// looked up again, and the backfill runs.
func TestPoller_TickMaintainsLinks(t *testing.T) {
	owner := uuid.New()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/series":
			_ = json.NewEncoder(w).Encode([]Series{*testSeries(42, 700, "TEST Show")})
		case "/api/v3/history":
			_ = json.NewEncoder(w).Encode(map[string]any{"records": []HistoryRecord{
				{EventType: "grabbed", DownloadID: "ABC", Series: testSeries(42, 700, "TEST Show")},
			}})
		default:
			_, _ = w.Write([]byte("[]"))
		}
	}))
	t.Cleanup(srv.Close)
	inst := baseInstance(srv.URL, owner)
	past := time.Now().Add(-time.Hour)
	inst.LastSeenAt = &past
	stale, older := uuid.New(), uuid.New()
	links := &fakeLinks{
		rows: map[uuid.UUID]*domain.SonarrLink{
			stale: {TopicID: stale, InstanceID: inst.ID, Series: domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show"}},
		},
		unlinked: []repo.UnlinkedSonarrTopic{{TopicID: older, UserID: owner, Infohash: "abc"}},
	}
	p := newTestPoller(&fakeInstances{list: []domain.SonarrInstance{inst}}, fakeAdmin{}, &fakeTopics{}).WithLinks(links)
	p.tick(context.Background(), map[uuid.UUID]time.Time{})

	if got := links.rows[stale].Series.ID; got != 42 {
		t.Errorf("stale link has series id %d, want 42", got)
	}
	if links.rows[older] == nil {
		t.Error("the older topic was not linked")
	}
}

// A second page can hold the grab that makes the answer ambiguous.
func TestClient_GrabsByDownloadID_ReadsEveryPage(t *testing.T) {
	var pages []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		rec := HistoryRecord{EventType: "grabbed", DownloadID: "ABC", Series: testSeries(7, 700, "TEST A")}
		if page == "2" {
			rec.Series = testSeries(8, 800, "TEST B")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"totalRecords": pageSize + 1, "records": []HistoryRecord{rec}})
	}))
	t.Cleanup(srv.Close)
	got, err := NewClient(srv.URL, "k", 5*time.Second).GrabsByDownloadID(context.Background(), "abc")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !slices.Equal(pages, []string{"1", "2"}) {
		t.Errorf("got %d grabs from pages %v, want 2 from 1 and 2", len(got), pages)
	}
}

// Even with no time left, each call finishes one topic, so a Sonarr slower
// than the budget still gets every topic linked in the end.
func TestPoller_LinkOlderTopics_AlwaysFinishesOneTopic(t *testing.T) {
	owner := uuid.New()
	srv, _ := grabsServer(t, http.StatusOK, HistoryRecord{EventType: "grabbed", DownloadID: "ABC", Series: testSeries(7, 700, "TEST Show")})
	links := &fakeLinks{}
	for range 2 {
		links.unlinked = append(links.unlinked, repo.UnlinkedSonarrTopic{TopicID: uuid.New(), UserID: owner, Infohash: "abc"})
	}
	p := newTestPoller(&fakeInstances{}, fakeAdmin{}, &fakeTopics{}).WithLinks(links)
	outOfTime := time.Now().Add(-time.Second)
	for want := 1; want <= 2; want++ {
		p.linkOlderTopics(context.Background(), []domain.SonarrInstance{baseInstance(srv.URL, owner)}, time.Now(), outOfTime)
		if len(links.rows) != want {
			t.Fatalf("after call %d: %d topics linked, want %d", want, len(links.rows), want)
		}
	}
}

// With the budget already spent, every instance still gets one lookup, so a
// slow instance cannot starve the ones after it, and none gets more than one.
func TestPoller_MaintainLinks_SpentBudgetStillServesEveryInstance(t *testing.T) {
	links := &fakeLinks{rows: map[uuid.UUID]*domain.SonarrLink{}}
	var answered []domain.SonarrInstance
	var counters []*int32
	for range 2 {
		srv, hits := seriesServer(t, http.StatusOK, []Series{*testSeries(42, 700, "TEST Show")})
		inst := baseInstance(srv.URL, uuid.New())
		for range 3 {
			id := uuid.New()
			links.rows[id] = &domain.SonarrLink{TopicID: id, InstanceID: inst.ID, Series: domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show"}}
		}
		answered, counters = append(answered, inst), append(counters, hits)
	}
	p := newTestPoller(&fakeInstances{}, fakeAdmin{}, &fakeTopics{}).WithLinks(links)
	p.linkBudget = -time.Second
	p.maintainLinks(context.Background(), answered, answered, time.Now())
	for i, hits := range counters {
		if got := atomic.LoadInt32(hits); got != 1 {
			t.Errorf("instance %d: %d lookups, want 1", i, got)
		}
	}
}

// The instance default is copied onto the topics it creates and onto no other.
func TestPoller_TitleDefaultAppliesToNewTopicsOnly(t *testing.T) {
	for _, existing := range []bool{false, true} {
		srv := historyServer([]HistoryRecord{{
			ID: 1, Date: time.Now().UTC(), Series: testSeries(7, 700, "TEST Show"), Data: HistoryData{NzbInfoURL: fakeURL},
		}})
		past := time.Now().Add(-time.Hour).UTC()
		inst := baseInstance(srv.URL, uuid.New())
		inst.LastSeenAt, inst.DefaultNormalizeTitle = &past, true
		ts := &fakeTopics{}
		if existing {
			ts.byURL = map[string]*domain.Topic{fakeURL: {ID: uuid.New(), URL: fakeURL, Extra: map[string]any{"source": topicSourceSonarr}}}
		}
		links := &fakeLinks{}
		newTestPoller(&fakeInstances{}, fakeAdmin{}, ts).WithLinks(links).pollOnce(context.Background(), inst)
		srv.Close()
		if len(links.rows) != 1 {
			t.Fatalf("existing=%v: %d links, want 1", existing, len(links.rows))
		}
		for _, l := range links.rows {
			if l.NormalizeTitle == existing {
				t.Errorf("existing=%v: NormalizeTitle = %v", existing, l.NormalizeTitle)
			}
		}
	}
}

// The link could not be stored with the topic. Both ways to link it later, the
// backfill and another grab, must keep the choice it was created with.
func TestPoller_TitleDefaultSurvivesAFailedLink(t *testing.T) {
	owner := uuid.New()
	grab := HistoryRecord{
		ID: 1, Date: time.Now().UTC(), EventType: "grabbed", DownloadID: "ABC", Series: testSeries(7, 700, "TEST Show"),
		Data: HistoryData{NzbInfoURL: fakeURL, TorrentInfoHash: "abc"},
	}
	srv, _ := grabsServer(t, http.StatusOK, grab)
	inst := baseInstance(srv.URL, owner)
	inst.DefaultNormalizeTitle = true
	ts, links := &fakeTopics{}, &fakeLinks{createErr: errors.New("db down")}
	p := newTestPoller(&fakeInstances{}, fakeAdmin{}, ts).WithLinks(links)
	p.processURL(context.Background(), inst, owner, grab)
	if len(ts.created) != 1 || len(links.rows) != 0 {
		t.Fatalf("created %d topics and %d links, want 1 and 0", len(ts.created), len(links.rows))
	}
	topic := ts.created[0]
	if topic.Extra[domain.TopicExtraSonarrNormalizeTitle] != "true" {
		t.Fatalf("the choice was not kept with the topic: %v", topic.Extra)
	}

	links.createErr = nil
	inst.DefaultNormalizeTitle = false // a later change of the default must not matter
	p.processURL(context.Background(), inst, owner, grab)
	if l := links.rows[topic.ID]; l == nil || !l.NormalizeTitle {
		t.Errorf("linked by a later grab: %+v, want the title setting on", l)
	}

	links.rows = nil
	links.unlinked = []repo.UnlinkedSonarrTopic{{TopicID: topic.ID, UserID: owner, Infohash: "abc", NormalizeTitle: true}}
	p.linkOlderTopics(context.Background(), []domain.SonarrInstance{inst}, time.Now(), time.Now().Add(linkBudget))
	if l := links.rows[topic.ID]; l == nil || !l.NormalizeTitle {
		t.Errorf("linked by the backfill: %+v, want the title setting on", l)
	}
}
