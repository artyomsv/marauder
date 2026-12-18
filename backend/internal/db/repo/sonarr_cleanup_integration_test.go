//go:build integration

package repo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

const cleanupURL = "http://sonarr.invalid:8989"

// cleanupSetup is one instance with the cleanup on and one linked topic.
type cleanupSetup struct {
	pool      *pgxpool.Pool
	instances *SonarrInstances
	links     *SonarrLinks
	owner     uuid.UUID
	inst      domain.SonarrInstance
	topic     *domain.Topic
	link      domain.SonarrLink
}

func newCleanupSetup(t *testing.T, action string) *cleanupSetup {
	t.Helper()
	pool := integrationPool(t)
	s := &cleanupSetup{pool: pool, instances: NewSonarrInstances(pool), links: NewSonarrLinks(pool), owner: seedUser(t, pool)}
	inst, err := s.instances.Create(context.Background(), testMasterKey(t), domain.SonarrInstance{
		Name: "TEST-cleanup", Enabled: true, URL: cleanupURL, APIKey: "TEST-key", OwnerUserID: &s.owner,
		CleanupMissing: true, CleanupGraceDays: 3, CleanupAction: action,
	})
	if err != nil {
		t.Fatalf("seed instance: %v", err)
	}
	t.Cleanup(func() { _ = s.instances.Delete(context.Background(), inst.ID) })
	if !inst.CleanupMissing || inst.CleanupGraceDays != 3 || inst.CleanupAction != action {
		t.Fatalf("cleanup settings did not round-trip: %+v", inst)
	}
	s.inst = *inst
	s.inst.APIKey = "" // an update keeps the stored key
	s.topic, s.link = s.addLinked(t, 700)
	return s
}

func (s *cleanupSetup) addLinked(t *testing.T, tvdb int) (*domain.Topic, domain.SonarrLink) {
	t.Helper()
	topic := seedTopic(t, s.pool, s.owner, domain.TopicStatusActive, nil)
	link := domain.SonarrLink{
		TopicID: topic.ID, InstanceID: s.inst.ID,
		Series: domain.SonarrSeries{ID: 7, TVDBID: tvdb, Title: "TEST Show", Year: 1970, Type: "standard"},
	}
	if err := s.links.Assign(context.Background(), s.owner, &link); err != nil {
		t.Fatalf("link topic: %v", err)
	}
	return topic, link
}

// mark marks the missing series and moves the marks the given days back.
func (s *cleanupSetup) mark(t *testing.T, daysAgo int, present ...int) []MissingLink {
	t.Helper()
	ctx := context.Background()
	if _, err := s.links.MarkMissing(ctx, s.inst.ID, cleanupURL, present); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE topic_sonarr_links SET missing_since = missing_since - make_interval(days => $2)
WHERE instance_id = $1 AND missing_since IS NOT NULL`, s.inst.ID, daysAgo); err != nil {
		t.Fatal(err)
	}
	return s.due(t)
}

func (s *cleanupSetup) due(t *testing.T) []MissingLink {
	t.Helper()
	due, err := s.links.ListDueForCleanup(context.Background(), s.inst.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	return due
}

func (s *cleanupSetup) marked(t *testing.T) bool {
	t.Helper()
	var n int
	if err := s.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM topic_sonarr_links WHERE topic_id = $1 AND missing_since IS NOT NULL`, s.topic.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func (s *cleanupSetup) topicExists(t *testing.T) bool {
	t.Helper()
	_, err := NewTopics(s.pool).GetByID(context.Background(), s.topic.ID, nil)
	if err != nil && !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	return err == nil
}

func TestSonarrCleanup_MarkAndReturn(t *testing.T) {
	s := newCleanupSetup(t, domain.SonarrCleanupDelete)
	ctx := context.Background()
	s.addLinked(t, 100)
	detached, _ := s.addLinked(t, 800)
	if err := s.links.Detach(ctx, detached.ID, s.owner); err != nil {
		t.Fatal(err)
	}

	if linked, err := s.links.LinkedSeries(ctx, s.inst.ID); err != nil || len(linked) != 2 {
		t.Errorf("LinkedSeries = %v, %v; want 100 and 700", linked, err)
	}
	if got, err := s.links.MarkMissing(ctx, s.inst.ID, "http://other.invalid", []int{100}); err != nil || len(got) != 0 {
		t.Errorf("marked for another url: %v, %v", got, err)
	}
	got, err := s.links.MarkMissing(ctx, s.inst.ID, cleanupURL, []int{100})
	if err != nil || len(got) != 1 {
		t.Fatalf("MarkMissing = %v, %v; want one", got, err)
	}
	m := got[0]
	if m.TopicID != s.topic.ID || m.UserID != s.owner || m.URL != s.topic.URL || m.DisplayName != s.topic.DisplayName ||
		m.TVDBID != 700 || m.SeriesTitle != "TEST Show" || m.TopicStatus != domain.TopicStatusActive || m.MissingSince == nil {
		t.Errorf("mark = %+v", m)
	}
	if again, err := s.links.MarkMissing(ctx, s.inst.ID, cleanupURL, []int{100}); err != nil || len(again) != 0 {
		t.Errorf("marked twice: %v, %v", again, err)
	}
	link, err := s.links.Get(ctx, s.topic.ID)
	if err != nil || link.CleanupAfter == nil || !link.CleanupAfter.Equal(m.MissingSince.AddDate(0, 0, 3)) || link.CleanupAction != domain.SonarrCleanupDelete {
		t.Errorf("link = %+v, %v; want the date and the action", link, err)
	}
	if due := s.due(t); len(due) != 0 {
		t.Errorf("due before the grace period ended: %v", due)
	}

	if back, err := s.links.ClearReturned(ctx, s.inst.ID, []int{100}); err != nil || len(back) != 0 {
		t.Errorf("cleared the mark of an absent series: %v, %v", back, err)
	}
	if back, err := s.links.ClearReturned(ctx, s.inst.ID, []int{700}); err != nil || len(back) != 1 || back[0].MissingSince != nil {
		t.Errorf("ClearReturned = %v, %v; want one", back, err)
	}
	if link, err := s.links.Get(ctx, s.topic.ID); err != nil || link.CleanupAfter != nil || link.CleanupAction != "" {
		t.Errorf("link after the return = %+v, %v", link, err)
	}
}

func TestSonarrCleanup_RemovesADueTopic(t *testing.T) {
	s := newCleanupSetup(t, domain.SonarrCleanupDelete)
	ctx := context.Background()
	due := s.mark(t, 4)
	if len(due) != 1 {
		t.Fatalf("due = %v, want one", due)
	}
	if done, err := s.links.PauseMissingTopic(ctx, s.inst.ID, cleanupURL, due[0]); err != nil || done != nil {
		t.Errorf("paused although the action is delete: %v, %v", done, err)
	}
	done, err := s.links.RemoveMissingTopic(ctx, s.inst.ID, cleanupURL, due[0])
	if err != nil || done == nil {
		t.Fatalf("RemoveMissingTopic = %v, %v", done, err)
	}
	if done.TopicID != s.topic.ID || done.UserID != s.owner || done.URL != s.topic.URL || done.SeriesTitle != "TEST Show" || done.MissingSince == nil {
		t.Errorf("removed = %+v", done)
	}
	if s.topicExists(t) {
		t.Error("the topic is still there")
	}
}

// Anything the user or the admin does between the sweep and the act wins.
func TestSonarrCleanup_AChangeInBetweenStopsIt(t *testing.T) {
	update := func(change func(*domain.SonarrInstance)) func(*testing.T, *cleanupSetup) {
		return func(t *testing.T, s *cleanupSetup) {
			t.Helper()
			inst := s.inst
			change(&inst)
			if _, err := s.instances.Update(context.Background(), testMasterKey(t), inst.ID, inst); err != nil {
				t.Fatal(err)
			}
		}
	}
	cases := map[string]struct {
		change func(*testing.T, *cleanupSetup)
		marked bool
	}{
		"another series": {func(t *testing.T, s *cleanupSetup) {
			l := s.link
			l.Series.TVDBID = 900
			if err := s.links.Assign(context.Background(), s.owner, &l); err != nil {
				t.Fatal(err)
			}
		}, false},
		"link removed": {func(t *testing.T, s *cleanupSetup) {
			if err := s.links.Detach(context.Background(), s.topic.ID, s.owner); err != nil {
				t.Fatal(err)
			}
		}, false},
		"series returned": {func(t *testing.T, s *cleanupSetup) {
			if _, err := s.links.ClearReturned(context.Background(), s.inst.ID, []int{700}); err != nil {
				t.Fatal(err)
			}
		}, false},
		"switched off":     {update(func(i *domain.SonarrInstance) { i.CleanupMissing = false }), false},
		"disabled":         {update(func(i *domain.SonarrInstance) { i.Enabled = false }), false},
		"another url":      {update(func(i *domain.SonarrInstance) { i.URL = "http://other.invalid" }), false},
		"another key":      {update(func(i *domain.SonarrInstance) { i.APIKey = "TEST-other" }), false},
		"longer grace":     {update(func(i *domain.SonarrInstance) { i.CleanupGraceDays = 30 }), true},
		"action now pause": {update(func(i *domain.SonarrInstance) { i.CleanupAction = domain.SonarrCleanupPause }), true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s := newCleanupSetup(t, domain.SonarrCleanupDelete)
			due := s.mark(t, 4)
			if len(due) != 1 {
				t.Fatalf("due = %v, want one", due)
			}
			tc.change(t, s)
			if got := s.marked(t); got != tc.marked {
				t.Errorf("marked = %v, want %v", got, tc.marked)
			}
			if done, err := s.links.RemoveMissingTopic(context.Background(), s.inst.ID, cleanupURL, due[0]); err != nil || done != nil {
				t.Errorf("RemoveMissingTopic = %v, %v; want nothing deleted", done, err)
			}
			if !s.topicExists(t) {
				t.Error("the topic was deleted")
			}
		})
	}
}

// A sweep and an admin who switches the cleanup off meet, in both orders. A mark
// that stayed would make the topic due at once when the cleanup is on again.
func TestSonarrCleanup_SwitchingOffDuringAMarkLeavesNoMark(t *testing.T) {
	mark := func(ctx context.Context, s *cleanupSetup, pool sonarrInstancesPool) error {
		_, err := (&SonarrLinks{pool: pool}).MarkMissing(ctx, s.inst.ID, cleanupURL, []int{100})
		return err
	}
	master := testMasterKey(t)
	switchOff := func(ctx context.Context, s *cleanupSetup, pool sonarrInstancesPool) error {
		inst := s.inst
		inst.CleanupMissing = false
		_, err := (&SonarrInstances{pool: pool}).Update(ctx, master, inst.ID, inst)
		return err
	}
	type step func(context.Context, *cleanupSetup, sonarrInstancesPool) error
	for name, order := range map[string][2]step{
		"the mark is first":   {mark, switchOff},
		"the switch is first": {switchOff, mark},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCleanupSetup(t, domain.SonarrCleanupDelete)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			tx, err := s.pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(context.Background()) }()
			if err := order[0](ctx, s, tx); err != nil {
				t.Fatal(err)
			}
			second := make(chan error, 1)
			go func() { second <- order[1](ctx, s, s.pool) }()
			s.waitUntilBlockedBy(ctx, t, tx.Conn().PgConn().PID(), second)
			if err := tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			if err := <-second; err != nil {
				t.Fatal(err)
			}
			if s.marked(t) {
				t.Error("a mark stayed after the cleanup was switched off")
			}
		})
	}
}

// waitUntilBlockedBy returns when a statement waits for the given connection.
func (s *cleanupSetup) waitUntilBlockedBy(ctx context.Context, t *testing.T, pid uint32, finished <-chan error) {
	t.Helper()
	for {
		var blocked bool
		if err := s.pool.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE $1::int = ANY(pg_blocking_pids(pid)))`, int32(pid)).Scan(&blocked); err != nil {
			t.Fatalf("wait for the second statement: %v", err)
		}
		if blocked {
			return
		}
		select {
		case err := <-finished:
			t.Fatalf("the second statement did not wait for the first one (err = %v)", err)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func TestSonarrCleanup_AnUnrelatedEditKeepsTheMark(t *testing.T) {
	s := newCleanupSetup(t, domain.SonarrCleanupDelete)
	s.mark(t, 1)
	s.inst.Name = "TEST-renamed"
	updated, err := s.instances.Update(context.Background(), testMasterKey(t), s.inst.ID, s.inst)
	if err != nil || updated.Name != "TEST-renamed" || updated.APIKey != "TEST-key" || updated.CleanupGraceDays != 3 {
		t.Fatalf("updated = %+v, %v", updated, err)
	}
	if !s.marked(t) {
		t.Error("a rename restarted the grace period")
	}
}

func TestSonarrCleanup_PausesOnce(t *testing.T) {
	s := newCleanupSetup(t, domain.SonarrCleanupPause)
	ctx := context.Background()
	topics := NewTopics(s.pool)
	running := reload(t, s.pool, s.topic.ID) // what a check in flight holds
	due := s.mark(t, 4)
	if len(due) != 1 {
		t.Fatalf("due = %v, want one", due)
	}
	if done, err := s.links.PauseMissingTopic(ctx, s.inst.ID, cleanupURL, due[0]); err != nil || done == nil || done.TopicStatus != domain.TopicStatusPaused {
		t.Fatalf("PauseMissingTopic = %+v, %v", done, err)
	}
	if err := topics.RecordCheckResult(ctx, running, "TEST-hash", false, time.Now().Add(time.Hour), "", ""); !errors.Is(err, ErrStaleCheckResult) {
		t.Errorf("a running check wrote over the pause: %v", err)
	}
	if got := reload(t, s.pool, s.topic.ID); got.Status != domain.TopicStatusPaused {
		t.Errorf("status = %s, want paused", got.Status)
	}
	if link, err := s.links.Get(ctx, s.topic.ID); err != nil || link.MissingHandledAt == nil || link.CleanupAfter != nil {
		t.Errorf("link = %+v, %v; want it handled and nothing pending", link, err)
	}
	if linked, err := s.links.LinkedSeries(ctx, s.inst.ID); err != nil || len(linked) != 0 {
		t.Errorf("LinkedSeries = %v, %v; want the handled link left out", linked, err)
	}

	// The user keeps the topic running. Neither the pause nor, after a change
	// of the action, the delete may touch it again.
	if err := topics.UpdateStatus(ctx, s.topic.ID, s.owner, domain.TopicStatusActive); err != nil {
		t.Fatal(err)
	}
	if again := s.due(t); len(again) != 0 {
		t.Errorf("due again: %v", again)
	}
	s.inst.CleanupAction = domain.SonarrCleanupDelete
	if _, err := s.instances.Update(ctx, testMasterKey(t), s.inst.ID, s.inst); err != nil {
		t.Fatal(err)
	}
	if again := s.due(t); len(again) != 0 {
		t.Errorf("a handled topic is due for deletion: %v", again)
	}

	if back, err := s.links.ClearReturned(ctx, s.inst.ID, []int{700}); err != nil || len(back) != 1 {
		t.Errorf("ClearReturned = %v, %v", back, err)
	}
	if link, err := s.links.Get(ctx, s.topic.ID); err != nil || link.MissingHandledAt != nil {
		t.Errorf("link after the return = %+v, %v", link, err)
	}
}

func TestSonarrCleanup_AlreadyPausedTopicIsOnlyHandled(t *testing.T) {
	s := newCleanupSetup(t, domain.SonarrCleanupPause)
	ctx := context.Background()
	if err := NewTopics(s.pool).UpdateStatus(ctx, s.topic.ID, s.owner, domain.TopicStatusPaused); err != nil {
		t.Fatal(err)
	}
	due := s.mark(t, 4)
	if len(due) != 1 {
		t.Fatalf("due = %v, want one", due)
	}
	if done, err := s.links.PauseMissingTopic(ctx, s.inst.ID, cleanupURL, due[0]); err != nil || done != nil {
		t.Errorf("PauseMissingTopic = %+v, %v; want nothing to report", done, err)
	}
	if again := s.due(t); len(again) != 0 {
		t.Errorf("due again: %v", again)
	}
}
