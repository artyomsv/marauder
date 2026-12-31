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

func newMockDeliveries(t *testing.T) (*Deliveries, pgxmock.PgxPoolIface) {
	t.Helper()
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock.NewPool: %v", err)
	}
	t.Cleanup(func() { mock.Close() })
	return &Deliveries{pool: mock}, mock
}

func TestDeliveries_Record_InsertsNew(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	topicID := uuid.New()
	clientID := uuid.New()
	mock.ExpectExec(`INSERT INTO topic_deliveries`).
		WithArgs(topicID, "abc123", "s02e06", &clientID, nil).
		WillReturnResult(pgconn.NewCommandTag("INSERT 0 1"))

	inserted, err := repo.Record(context.Background(), &domain.TopicDelivery{
		TopicID:  topicID,
		Infohash: "abc123",
		Label:    "s02e06",
		ClientID: &clientID,
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
	if !inserted {
		t.Error("expected inserted=true for a new delivery")
	}
}

func TestDeliveries_DeleteByInfohashes_EmptyIsNoOp(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	// No SQL expectation registered: an empty set must short-circuit without
	// touching the pool.
	n, err := repo.DeleteByInfohashes(context.Background(), uuid.New(), nil)
	if err != nil {
		t.Fatalf("DeleteByInfohashes(empty): %v", err)
	}
	if n != 0 {
		t.Errorf("rows = %d, want 0 for an empty set", n)
	}
}

func TestDeliveries_DeleteByInfohashes_DeletesRows(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	topicID := uuid.New()
	hashes := []string{"aaa", "bbb"}
	mock.ExpectExec(`DELETE FROM topic_deliveries WHERE topic_id = \$1 AND infohash = ANY\(\$2\)`).
		WithArgs(topicID, hashes).
		WillReturnResult(pgconn.NewCommandTag("DELETE 2"))

	n, err := repo.DeleteByInfohashes(context.Background(), topicID, hashes)
	if err != nil {
		t.Fatalf("DeleteByInfohashes: %v", err)
	}
	if n != 2 {
		t.Errorf("rows = %d, want 2", n)
	}
}

func TestDeliveries_Record_DuplicateIsNoOp(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	topicID := uuid.New()
	mock.ExpectExec(`INSERT INTO topic_deliveries`).
		WithArgs(topicID, "dup", "", (*uuid.UUID)(nil), nil).
		WillReturnResult(pgconn.NewCommandTag("INSERT 0 0")) // ON CONFLICT DO NOTHING

	inserted, err := repo.Record(context.Background(), &domain.TopicDelivery{
		TopicID:  topicID,
		Infohash: "dup",
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
	if inserted {
		t.Error("expected inserted=false when the delivery already exists")
	}
}

func TestDeliveries_ListForTopic(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	topicID := uuid.New()
	id1 := uuid.New()
	clientID := uuid.New()
	now := time.Date(2026, 5, 30, 12, 0, 0, 0, time.UTC)

	rows := pgxmock.NewRows([]string{"id", "topic_id", "infohash", "label", "client_id", "delivered_at", "import_state", "import_detail", "files", "completed"}).
		AddRow(id1, topicID, "hash1", "s01e01", &clientID, now, domain.ImportBlocked, "TEST reason", []byte(`[{"path":"TEST.S01E01.mkv","size":1}]`), true)
	mock.ExpectQuery(`SELECT id, topic_id, infohash, label, client_id, delivered_at`).
		WithArgs(topicID).
		WillReturnRows(rows)

	got, err := repo.ListForTopic(context.Background(), topicID)
	if err != nil {
		t.Fatalf("ListForTopic: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d deliveries, want 1", len(got))
	}
	if got[0].Infohash != "hash1" || got[0].Label != "s01e01" {
		t.Errorf("unexpected delivery: %+v", got[0])
	}
	if got[0].ImportState != domain.ImportBlocked || got[0].ImportDetail != "TEST reason" {
		t.Errorf("import result not scanned: %+v", got[0])
	}
	if got[0].ClientID == nil || *got[0].ClientID != clientID {
		t.Errorf("client id not scanned: %+v", got[0].ClientID)
	}
	if len(got[0].Files) != 1 || got[0].Files[0].Path != "TEST.S01E01.mkv" {
		t.Errorf("files not decoded: %+v", got[0].Files)
	}
	if !got[0].Completed {
		t.Error("completed not scanned")
	}
}

func TestDeliveries_MarkCompleted_ReturnsTrueOnTransition(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	deliveryID := uuid.New()
	mock.ExpectExec(`(?s)UPDATE topic_deliveries d\s+SET completed_at = now\(\).*WHERE d\.id = \$1 AND d\.completed_at IS NULL`).
		WithArgs(deliveryID).
		WillReturnResult(pgconn.NewCommandTag("UPDATE 1"))

	won, err := repo.MarkCompleted(context.Background(), deliveryID)
	if err != nil {
		t.Fatalf("MarkCompleted: %v", err)
	}
	if !won {
		t.Error("expected won=true when one row updated")
	}
}

func TestDeliveries_MarkCompleted_ReturnsFalseWhenAlreadyComplete(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	deliveryID := uuid.New()
	mock.ExpectExec(`(?s)UPDATE topic_deliveries d\s+SET completed_at = now\(\).*WHERE d\.id = \$1 AND d\.completed_at IS NULL`).
		WithArgs(deliveryID).
		WillReturnResult(pgconn.NewCommandTag("UPDATE 0"))

	won, err := repo.MarkCompleted(context.Background(), deliveryID)
	if err != nil {
		t.Fatalf("MarkCompleted: %v", err)
	}
	if won {
		t.Error("expected won=false when no row updated (already completed)")
	}
}

func TestDeliveries_ListInFlight_ReturnsIncompleteDeliveries(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	deliveryID := uuid.New()
	topicID := uuid.New()
	userID := uuid.New()
	notifierID := uuid.New()
	clientID := uuid.New()

	rows := pgxmock.NewRows([]string{"d.id", "d.topic_id", "t.user_id", "t.notifier_id", "d.client_id", "d.infohash", "d.label", "t.display_name", "t.url"}).
		AddRow(deliveryID, topicID, userID, &notifierID, &clientID, "abc123", "s01e01", "Test Topic", "https://tracker.example/viewtopic.php?t=1")
	mock.ExpectQuery(`SELECT d\.id, d\.topic_id, t\.user_id, t\.notifier_id, d\.client_id, d\.infohash, d\.label, t\.display_name, t\.url`).
		WillReturnRows(rows)

	got, err := repo.ListInFlight(context.Background())
	if err != nil {
		t.Fatalf("ListInFlight: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d deliveries, want 1", len(got))
	}
	if got[0].DeliveryID != deliveryID || got[0].TopicID != topicID {
		t.Errorf("unexpected ids: got %+v", got[0])
	}
	if got[0].Infohash != "abc123" || got[0].Label != "s01e01" || got[0].DisplayName != "Test Topic" {
		t.Errorf("unexpected values: %+v", got[0])
	}
	if got[0].URL != "https://tracker.example/viewtopic.php?t=1" {
		t.Errorf("url not scanned correctly: %+v", got[0].URL)
	}
	if got[0].NotifierID == nil || *got[0].NotifierID != notifierID {
		t.Errorf("notifier_id not scanned correctly: %+v", got[0].NotifierID)
	}
}

// ---------- DeleteForTopic ----------

// TestDeliveries_DeleteForTopic_RemovesAllRows also pins the ownership join:
// the DELETE must key on the owning user, not on topic_id alone, so passing an
// id the caller does not own can never delete another user's history even if a
// future caller forgets its own ownership check.
func TestDeliveries_DeleteForTopic_RemovesAllRows(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	topicID, userID := uuid.New(), uuid.New()
	mock.ExpectExec(`(?s)DELETE FROM topic_deliveries d.*`+
		`USING topics t.*`+
		`WHERE d\.topic_id = t\.id AND t\.id = \$1 AND t\.user_id = \$2`).
		WithArgs(topicID, userID).
		WillReturnResult(pgxmock.NewResult("DELETE", 3))

	n, err := repo.DeleteForTopic(context.Background(), topicID, userID)
	if err != nil {
		t.Fatalf("DeleteForTopic: unexpected error: %v", err)
	}
	if n != 3 {
		t.Fatalf("DeleteForTopic: want 3 rows, got %d", n)
	}
}

// TestDeliveries_DeleteForTopic_ForeignTopicRemovesNothing is the point of the
// ownership join: the statement is well-formed but matches no row, so the
// method reports zero rather than deleting someone else's history.
func TestDeliveries_DeleteForTopic_ForeignTopicRemovesNothing(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	mock.ExpectExec(`DELETE FROM topic_deliveries`).
		WithArgs(pgxmock.AnyArg(), pgxmock.AnyArg()).
		WillReturnResult(pgxmock.NewResult("DELETE", 0))

	n, err := repo.DeleteForTopic(context.Background(), uuid.New(), uuid.New())
	if err != nil {
		t.Fatalf("DeleteForTopic: unexpected error: %v", err)
	}
	if n != 0 {
		t.Fatalf("DeleteForTopic: want 0 rows for a foreign topic, got %d", n)
	}
}

func TestDeliveries_DeleteForTopic_DBError(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	dbErr := errors.New("connection refused")
	mock.ExpectExec(`DELETE FROM topic_deliveries`).
		WithArgs(pgxmock.AnyArg(), pgxmock.AnyArg()).
		WillReturnError(dbErr)

	if _, err := repo.DeleteForTopic(context.Background(), uuid.New(), uuid.New()); !errors.Is(err, dbErr) {
		t.Fatalf("DeleteForTopic: want wrapped %v, got %v", dbErr, err)
	}
}

func TestDeliveries_Record_StoresFiles(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	topicID := uuid.New()
	mock.ExpectExec(`INSERT INTO topic_deliveries \(topic_id, infohash, label, client_id, files\)`).
		WithArgs(topicID, "abc", "Show", (*uuid.UUID)(nil), []byte(`[{"path":"E01.mkv","size":100}]`)).
		WillReturnResult(pgconn.NewCommandTag("INSERT 0 1"))

	if _, err := repo.Record(context.Background(), &domain.TopicDelivery{
		TopicID: topicID, Infohash: "abc", Label: "Show",
		Files: []domain.TorrentFile{{Path: "E01.mkv", Size: 100}},
	}); err != nil {
		t.Fatalf("Record: %v", err)
	}
}

// latestFilesQuery pins the baseline rule (issue #205): the newest row of
// ANOTHER infohash, with or without a file list.
const latestFilesQuery = `SELECT files FROM topic_deliveries\s+WHERE topic_id = \$1 AND infohash <> \$2\s+ORDER BY delivered_at DESC\s+LIMIT 1`

func TestDeliveries_LatestFiles_NoRowsIsNil(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	topicID := uuid.New()
	mock.ExpectQuery(latestFilesQuery).
		WithArgs(topicID, "cur").
		WillReturnRows(pgxmock.NewRows([]string{"files"}))

	got, err := repo.LatestFiles(context.Background(), topicID, "cur")
	if err != nil || got != nil {
		t.Errorf("LatestFiles = (%v, %v), want (nil, nil)", got, err)
	}
}

// A newest row without a list (a magnet) means the previous version's files
// are unknown: no baseline, rather than falling back to an older list.
func TestDeliveries_LatestFiles_NullNewestIsNil(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	topicID := uuid.New()
	mock.ExpectQuery(latestFilesQuery).
		WithArgs(topicID, "cur").
		WillReturnRows(pgxmock.NewRows([]string{"files"}).AddRow([]byte(nil)))

	got, err := repo.LatestFiles(context.Background(), topicID, "cur")
	if err != nil || got != nil {
		t.Errorf("LatestFiles = (%v, %v), want (nil, nil)", got, err)
	}
}

func TestDeliveries_LatestFiles_DecodesList(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	topicID := uuid.New()
	mock.ExpectQuery(latestFilesQuery).
		WithArgs(topicID, "cur").
		WillReturnRows(pgxmock.NewRows([]string{"files"}).AddRow([]byte(`[{"path":"E01.mkv","size":100}]`)))

	got, err := repo.LatestFiles(context.Background(), topicID, "cur")
	want := []domain.TorrentFile{{Path: "E01.mkv", Size: 100}}
	if err != nil || len(got) != 1 || got[0] != want[0] {
		t.Errorf("LatestFiles = (%v, %v), want (%v, nil)", got, err, want)
	}
}

// SetFiles fills in the file list of one delivery once its only-new-files
// selection has succeeded (issue #205).
func TestDeliveries_SetFiles_UpdatesNamedRow(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	topicID := uuid.New()
	mock.ExpectExec(`UPDATE topic_deliveries SET files = \$3 WHERE topic_id = \$1 AND infohash = \$2`).
		WithArgs(topicID, "abc", []byte(`[{"path":"E01.mkv","size":100}]`)).
		WillReturnResult(pgconn.NewCommandTag("UPDATE 1"))

	if err := repo.SetFiles(context.Background(), topicID, "abc",
		[]domain.TorrentFile{{Path: "E01.mkv", Size: 100}}); err != nil {
		t.Fatalf("SetFiles: %v", err)
	}
}

func TestDeliveries_SetFiles_DBError(t *testing.T) {
	repo, mock := newMockDeliveries(t)
	t.Cleanup(func() { assertExpectationsMet(t, mock) })

	dbErr := errors.New("connection reset")
	mock.ExpectExec(`UPDATE topic_deliveries SET files`).
		WithArgs(pgxmock.AnyArg(), "abc", pgxmock.AnyArg()).
		WillReturnError(dbErr)

	if err := repo.SetFiles(context.Background(), uuid.New(), "abc",
		[]domain.TorrentFile{{Path: "E01.mkv", Size: 100}}); !errors.Is(err, dbErr) {
		t.Fatalf("SetFiles: want wrapped %v, got %v", dbErr, err)
	}
}
