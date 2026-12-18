package repo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// What the SQL does is covered by sonarr_links_integration_test.go. These
// tests cover what surrounds it: scanning, arguments and error mapping.

// fakeLinksPool extends fakeSonarrPool with a command tag and errors.
type fakeLinksPool struct {
	fakeSonarrPool
	tag       string
	err       error
	queryArgs []any
}

func (p *fakeLinksPool) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	p.execArgs = args
	return pgconn.NewCommandTag(p.tag), p.err
}

func (p *fakeLinksPool) Query(_ context.Context, _ string, args ...any) (pgx.Rows, error) {
	p.queryArgs = args
	if p.err != nil {
		return nil, p.err
	}
	return &fakeSonarrRows{rows: p.rows}, nil
}

func testLink() *domain.SonarrLink {
	return &domain.SonarrLink{
		TopicID: uuid.New(), InstanceID: uuid.New(),
		Series:       domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "anime"},
		GrabbedTitle: "TEST grab", GrabbedDownloadID: "ABC", ValidatedAt: time.Unix(0, 0).UTC(),
	}
}

func linkRow(l *domain.SonarrLink) []any {
	return []any{l.TopicID, l.InstanceID, l.Series.ID, l.Series.TVDBID, l.Series.Title,
		l.Series.Year, l.Series.Type, l.GrabbedTitle, l.GrabbedDownloadID, l.NormalizeTitle, l.ValidatedAt,
		l.MissingHandledAt, l.CleanupAfter, l.CleanupAction}
}

func TestSonarrLinks_Create_ReportsWhetherARowWasWritten(t *testing.T) {
	for tag, want := range map[string]bool{"INSERT 0 1": true, "INSERT 0 0": false} {
		got, err := (&SonarrLinks{pool: &fakeLinksPool{tag: tag}}).Create(context.Background(), testLink())
		if err != nil || got != want {
			t.Errorf("%s: created = %v, %v; want %v", tag, got, err, want)
		}
	}
}

func TestSonarrLinks_Reads(t *testing.T) {
	ctx := context.Background()
	a, b := testLink(), testLink()
	r := &SonarrLinks{pool: &fakeLinksPool{fakeSonarrPool: fakeSonarrPool{row: linkRow(a), rows: [][]any{linkRow(a), linkRow(b)}}}}

	if got, err := r.Get(ctx, a.TopicID); err != nil || *got != *a {
		t.Errorf("Get = %+v, %v; want %+v", got, err, a)
	}
	byTopic, err := r.ListForUser(ctx, uuid.New())
	if err != nil || len(byTopic) != 2 || *byTopic[a.TopicID] != *a || *byTopic[b.TopicID] != *b {
		t.Errorf("ListForUser = %v, %v", byTopic, err)
	}
	if stale, err := r.ListStale(ctx, a.InstanceID, time.Now(), 5); err != nil || len(stale) != 2 {
		t.Errorf("ListStale = %v, %v", stale, err)
	}
}

func TestSonarrLinks_Get_NotFoundMapped(t *testing.T) {
	r := &SonarrLinks{pool: &fakeLinksPool{fakeSonarrPool: fakeSonarrPool{queryRowErr: pgx.ErrNoRows}}}
	if _, err := r.Get(context.Background(), uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

// A nil exclude list must not reach Postgres as NULL: `id = ANY(NULL)` would
// filter out every row.
func TestSonarrLinks_ListUnlinked_NilExcludeIsEmpty(t *testing.T) {
	want := UnlinkedSonarrTopic{TopicID: uuid.New(), UserID: uuid.New(), Infohash: "abc", GrabbedTitle: "TEST grab", NormalizeTitle: true}
	fp := &fakeLinksPool{fakeSonarrPool: fakeSonarrPool{rows: [][]any{{want.TopicID, want.UserID, want.Infohash, want.GrabbedTitle, want.NormalizeTitle}}}}
	got, err := (&SonarrLinks{pool: fp}).ListUnlinked(context.Background(), nil, 5)
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
	if ids, ok := fp.queryArgs[0].([]uuid.UUID); !ok || ids == nil {
		t.Errorf("exclude argument = %#v, want an empty slice", fp.queryArgs[0])
	}
}

func TestSonarrLinks_RefreshSeries_IsGuardedByIdentity(t *testing.T) {
	fp := &fakeLinksPool{tag: "UPDATE 1"}
	l := testLink()
	if err := (&SonarrLinks{pool: fp}).RefreshSeries(context.Background(), l.TopicID, l.InstanceID, l.Series); err != nil {
		t.Fatal(err)
	}
	if fp.execArgs[0] != l.TopicID || fp.execArgs[1] != l.InstanceID || fp.execArgs[2] != l.Series.TVDBID {
		t.Errorf("guard args = %v", fp.execArgs[:3])
	}
}

func TestSonarrLinks_SetNormalizeTitle_NoRowIsNotFound(t *testing.T) {
	for tag, want := range map[string]error{"UPDATE 1": nil, "UPDATE 0": ErrNotFound} {
		r := &SonarrLinks{pool: &fakeLinksPool{tag: tag}}
		if err := r.SetNormalizeTitle(context.Background(), uuid.New(), uuid.New(), true); !errors.Is(err, want) {
			t.Errorf("%s: err = %v, want %v", tag, err, want)
		}
	}
}

func TestSonarrLinks_AssignAndDetach_NoRowIsNotFound(t *testing.T) {
	ctx := context.Background()
	for tag, want := range map[string]error{"UPDATE 1": nil, "UPDATE 0": ErrNotFound} {
		r := &SonarrLinks{pool: &fakeLinksPool{tag: tag}}
		if err := r.Assign(ctx, uuid.New(), testLink()); !errors.Is(err, want) {
			t.Errorf("Assign %s: err = %v, want %v", tag, err, want)
		}
		if err := r.Detach(ctx, uuid.New(), uuid.New()); !errors.Is(err, want) {
			t.Errorf("Detach %s: err = %v, want %v", tag, err, want)
		}
	}
}

func TestSonarrLinks_ErrorsAreReturned(t *testing.T) {
	ctx, down := context.Background(), errors.New("db down")
	r := &SonarrLinks{pool: &fakeLinksPool{err: down, fakeSonarrPool: fakeSonarrPool{queryRowErr: down}}}
	id := uuid.New()
	calls := map[string]func() error{
		"Create":            func() error { _, err := r.Create(ctx, testLink()); return err },
		"Get":               func() error { _, err := r.Get(ctx, id); return err },
		"ListForUser":       func() error { _, err := r.ListForUser(ctx, id); return err },
		"ListStale":         func() error { _, err := r.ListStale(ctx, id, time.Now(), 1); return err },
		"ListUnlinked":      func() error { _, err := r.ListUnlinked(ctx, nil, 1); return err },
		"RefreshSeries":     func() error { return r.RefreshSeries(ctx, id, id, domain.SonarrSeries{}) },
		"SetNormalizeTitle": func() error { return r.SetNormalizeTitle(ctx, id, id, true) },
		"Assign":            func() error { return r.Assign(ctx, id, testLink()) },
		"Detach":            func() error { return r.Detach(ctx, id, id) },
		"MarkValidated":     func() error { return r.MarkValidated(ctx, id) },
	}
	for name, call := range calls {
		if err := call(); !errors.Is(err, down) {
			t.Errorf("%s: err = %v, want the database error", name, err)
		}
	}
}
