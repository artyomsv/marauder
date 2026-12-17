package repo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v5"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// What the SQL does is covered by delivery_imports_integration_test.go.

func TestDeliveries_ListOpenImports_Scans(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })
	at := time.Unix(0, 0).UTC()
	want := domain.OpenImport{
		DeliveryID: uuid.New(), TopicID: uuid.New(), UserID: uuid.New(), Infohash: "abc", DisplayName: "TEST topic",
		URL: "https://tracker.invalid/1", DeliveredAt: at, Since: at.Add(time.Minute), State: domain.ImportBlocked, Detail: "TEST reason",
		HelpTries: 2, HelpNote: "TEST note",
		InstanceID: uuid.New(), SeriesTVDB: 700, SeriesTitle: "TEST Show",
	}
	mock.ExpectQuery(`FROM topic_deliveries d`).WithArgs(5).WillReturnRows(pgxmock.NewRows([]string{
		"id", "topic_id", "user_id", "notifier_id", "infohash", "display_name", "url",
		"delivered_at", "since", "import_state", "import_detail", "import_help_tries", "import_help_note", "instance_id", "tvdb_id", "series_title",
	}).AddRow(want.DeliveryID, want.TopicID, want.UserID, want.NotifierID, want.Infohash, want.DisplayName, want.URL,
		want.DeliveredAt, want.Since, want.State, want.Detail, want.HelpTries, want.HelpNote, want.InstanceID, want.SeriesTVDB, want.SeriesTitle))
	got, err := repo.ListOpenImports(context.Background(), 5)
	if err != nil || len(got) != 1 || *got[0] != want {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestDeliveries_SetImportResult_OnlyOneCallerWins(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })
	id := uuid.New()
	for tag, want := range map[string]bool{"UPDATE 1": true, "UPDATE 0": false} {
		mock.ExpectExec(`UPDATE topic_deliveries SET import_state`).WithArgs(id, "pending", "blocked", "TEST reason").
			WillReturnResult(pgconn.NewCommandTag(tag))
		won, err := repo.SetImportResult(context.Background(), id, domain.ImportPending, domain.ImportBlocked, "TEST reason")
		if err != nil || won != want {
			t.Errorf("%s: won = %v, %v; want %v", tag, won, err, want)
		}
	}
}

func TestDeliveries_ImportErrorsAreReturned(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })
	ctx, id, down := context.Background(), uuid.New(), errors.New("db down")
	mock.ExpectQuery(`FROM topic_deliveries d`).WithArgs(1).WillReturnError(down)
	mock.ExpectExec(`SET import_state`).WithArgs(id, "pending", "imported", "").WillReturnError(down)
	mock.ExpectExec(`SET import_checked_at`).WithArgs(id).WillReturnError(down)
	mock.ExpectExec(`SET import_help_tries`).WithArgs(id, time.Time{}, 1, "TEST note").WillReturnError(down)
	mock.ExpectExec(`SET import_state = 'pending'`).WithArgs(id, id).WillReturnError(down)
	if _, err := repo.ListOpenImports(ctx, 1); !errors.Is(err, down) {
		t.Errorf("ListOpenImports: %v", err)
	}
	if _, err := repo.SetImportResult(ctx, id, domain.ImportPending, domain.ImportImported, ""); !errors.Is(err, down) {
		t.Errorf("SetImportResult: %v", err)
	}
	if err := repo.MarkImportChecked(ctx, id); !errors.Is(err, down) {
		t.Errorf("MarkImportChecked: %v", err)
	}
	if _, err := repo.SetImportHelp(ctx, id, time.Time{}, 1, "TEST note"); !errors.Is(err, down) {
		t.Errorf("SetImportHelp: %v", err)
	}
	if err := repo.ReopenImport(ctx, id, id); !errors.Is(err, down) {
		t.Errorf("ReopenImport: %v", err)
	}
}

func TestDeliveries_ReopenImport_NoRowIsNotFound(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })
	topic, user := uuid.New(), uuid.New()
	for tag, want := range map[string]error{"UPDATE 1": nil, "UPDATE 0": ErrNotFound} {
		mock.ExpectExec(`SET import_state = 'pending'`).WithArgs(topic, user).WillReturnResult(pgconn.NewCommandTag(tag))
		if err := repo.ReopenImport(context.Background(), topic, user); !errors.Is(err, want) {
			t.Errorf("%s: err = %v, want %v", tag, err, want)
		}
	}
}
