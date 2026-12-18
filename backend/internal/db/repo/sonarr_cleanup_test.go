package repo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// What the SQL does is covered by sonarr_cleanup_integration_test.go.

func testMissing() MissingLink {
	since := time.Unix(0, 0).UTC()
	return MissingLink{TopicID: uuid.New(), UserID: uuid.New(), DisplayName: "TEST topic", URL: "https://tracker.invalid/1",
		TopicStatus: domain.TopicStatusActive, TVDBID: 700, SeriesTitle: "TEST Show", MissingSince: &since}
}

func missingRow(m MissingLink) []any {
	return []any{m.TopicID, m.UserID, m.NotifierID, m.DisplayName, m.URL, m.TopicStatus, m.TVDBID, m.SeriesTitle, m.MissingSince}
}

func TestSonarrCleanup_Act(t *testing.T) {
	m, instance, down := testMissing(), uuid.New(), errors.New("db down")
	acts := map[string]struct {
		run    func(*SonarrLinks) (*MissingLink, error)
		action string
	}{
		"remove": {func(r *SonarrLinks) (*MissingLink, error) {
			return r.RemoveMissingTopic(context.Background(), instance, "http://s", m)
		}, domain.SonarrCleanupDelete},
		"pause": {func(r *SonarrLinks) (*MissingLink, error) {
			return r.PauseMissingTopic(context.Background(), instance, "http://s", m)
		}, domain.SonarrCleanupPause},
	}
	for name, act := range acts {
		t.Run(name, func(t *testing.T) {
			fp := &fakeLinksPool{fakeSonarrPool: fakeSonarrPool{row: missingRow(m)}}
			got, err := act.run(&SonarrLinks{pool: fp})
			if err != nil || got == nil || *got != m {
				t.Errorf("got %+v, %v; want %+v", got, err, m)
			}
			want := []any{m.TopicID, instance, m.TVDBID, m.MissingSince, "http://s", act.action}
			for i, arg := range want {
				if fp.queryRowArgs[i] != arg {
					t.Errorf("guard argument %d = %v, want %v", i+1, fp.queryRowArgs[i], arg)
				}
			}
			if got, err := act.run(&SonarrLinks{pool: &fakeLinksPool{fakeSonarrPool: fakeSonarrPool{queryRowErr: pgx.ErrNoRows}}}); got != nil || err != nil {
				t.Errorf("no row: %v, %v; want nothing done and no error", got, err)
			}
			if _, err := act.run(&SonarrLinks{pool: &fakeLinksPool{fakeSonarrPool: fakeSonarrPool{queryRowErr: down}}}); !errors.Is(err, down) {
				t.Errorf("err = %v, want %v", err, down)
			}
		})
	}
}

// A nil list must not reach Postgres as NULL: NOT (id = ANY(NULL)) is never
// true.
func TestSonarrCleanup_MarkMissing_NilPresentIsEmpty(t *testing.T) {
	m := testMissing()
	fp := &fakeLinksPool{fakeSonarrPool: fakeSonarrPool{rows: [][]any{missingRow(m)}}}
	got, err := (&SonarrLinks{pool: fp}).MarkMissing(context.Background(), uuid.New(), "http://s", nil)
	if err != nil || len(got) != 1 || got[0] != m {
		t.Errorf("got %+v, %v; want %+v", got, err, m)
	}
	if ids, ok := fp.queryArgs[2].([]int); !ok || ids == nil {
		t.Errorf("present argument = %#v, want an empty slice", fp.queryArgs[2])
	}
}

func TestSonarrCleanup_ReadErrorsAreReturned(t *testing.T) {
	down := errors.New("db down")
	r := &SonarrLinks{pool: &fakeLinksPool{err: down}}
	if _, err := r.LinkedSeries(context.Background(), uuid.New()); !errors.Is(err, down) {
		t.Errorf("LinkedSeries: %v", err)
	}
	if _, err := r.ListDueForCleanup(context.Background(), uuid.New(), 5); !errors.Is(err, down) {
		t.Errorf("ListDueForCleanup: %v", err)
	}
}
