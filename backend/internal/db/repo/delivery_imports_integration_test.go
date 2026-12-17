//go:build integration

package repo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

func TestDeliveryImportsLifecycle(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	owner := seedUser(t, pool)
	instances, links, deliveries := NewSonarrInstances(pool), NewSonarrLinks(pool), NewDeliveries(pool)
	instanceID := seedSonarrInstance(t, instances, owner)
	inst, err := instances.Get(ctx, testMasterKey(t), instanceID)
	if err != nil {
		t.Fatal(err)
	}
	inst.Enabled = true
	if _, err := instances.Update(ctx, testMasterKey(t), instanceID, *inst); err != nil {
		t.Fatal(err)
	}

	// complete delivers one torrent to a new topic and finishes the download.
	complete := func(linked, detached bool) (topicID, deliveryID uuid.UUID) {
		t.Helper()
		topic := seedTopic(t, pool, owner, domain.TopicStatusActive, nil)
		if linked {
			if err := links.Assign(ctx, owner, &domain.SonarrLink{
				TopicID: topic.ID, InstanceID: instanceID,
				Series: domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Type: "standard"},
			}); err != nil {
				t.Fatal(err)
			}
		}
		if detached {
			if err := links.Detach(ctx, topic.ID, owner); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := deliveries.Record(ctx, &domain.TopicDelivery{TopicID: topic.ID, Infohash: uuid.NewString(), Label: "TEST"}); err != nil {
			t.Fatal(err)
		}
		list, err := deliveries.ListForTopic(ctx, topic.ID)
		if err != nil || len(list) != 1 || list[0].ImportState != "" {
			t.Fatalf("new delivery = %+v, %v; want one without an import state", list, err)
		}
		if won, err := deliveries.MarkCompleted(ctx, list[0].ID); err != nil || !won {
			t.Fatalf("complete = %v, %v", won, err)
		}
		return topic.ID, list[0].ID
	}
	state := func(topicID uuid.UUID) domain.TopicDelivery {
		t.Helper()
		list, err := deliveries.ListForTopic(ctx, topicID)
		if err != nil || len(list) != 1 {
			t.Fatalf("deliveries = %v, %v", list, err)
		}
		return *list[0]
	}
	open := func(id uuid.UUID) *domain.OpenImport {
		t.Helper()
		list, err := deliveries.ListOpenImports(ctx, 1000)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range list {
			if d.DeliveryID == id {
				return d
			}
		}
		return nil
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}

	for name, tc := range map[string]struct{ linked, detached bool }{"never linked": {false, false}, "link removed": {true, true}} {
		topicID, id := complete(tc.linked, tc.detached)
		if got := state(topicID); got.ImportState != "" || open(id) != nil {
			t.Errorf("%s: state %q is watched", name, got.ImportState)
		}
	}

	topicID, id := complete(true, false)
	got := open(id)
	if got == nil || got.State != domain.ImportPending || got.TopicID != topicID || got.UserID != owner ||
		got.InstanceID != instanceID || got.SeriesTVDB != 700 || got.SeriesTitle != "TEST Show" {
		t.Fatalf("open import = %+v", got)
	}

	// The topic shows "pending" only while somebody asks.
	if got := state(topicID).ImportState; got != domain.ImportPending {
		t.Errorf("watched delivery shows %q, want pending", got)
	}
	if err := links.Detach(ctx, topicID, owner); err != nil {
		t.Fatal(err)
	}
	if got := state(topicID).ImportState; got != "" || open(id) != nil {
		t.Errorf("delivery of a topic without its link shows %q", got)
	}
	if err := links.Assign(ctx, owner, &domain.SonarrLink{
		TopicID: topicID, InstanceID: instanceID,
		Series: domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Type: "standard"},
	}); err != nil {
		t.Fatal(err)
	}

	// A look pauses the delivery: a minute when it is fresh, longer when not.
	if err := deliveries.MarkImportChecked(ctx, id); err != nil {
		t.Fatal(err)
	}
	if open(id) != nil {
		t.Error("due again right after a look")
	}
	exec(`UPDATE topic_deliveries SET import_checked_at = now() - interval '2 minutes' WHERE id = $1`, id)
	if open(id) == nil {
		t.Error("a fresh delivery is not due after two minutes")
	}
	exec(`UPDATE topic_deliveries SET completed_at = now() - interval '2 hours' WHERE id = $1`, id)
	if open(id) != nil {
		t.Error("an older delivery is due after two minutes")
	}
	exec(`UPDATE topic_deliveries SET import_checked_at = NULL WHERE id = $1`, id)

	if won, err := deliveries.SetImportResult(ctx, id, domain.ImportPending, domain.ImportBlocked, "TEST reason"); err != nil || !won {
		t.Fatalf("blocked = %v, %v", won, err)
	}
	if won, err := deliveries.SetImportResult(ctx, id, domain.ImportPending, domain.ImportBlocked, "again"); err != nil || won {
		t.Errorf("the same change won twice: %v, %v", won, err)
	}
	if got := state(topicID); got.ImportState != domain.ImportBlocked || got.ImportDetail != "TEST reason" {
		t.Errorf("delivery = %+v", got)
	}
	exec(`UPDATE topic_deliveries SET import_checked_at = NULL WHERE id = $1`, id)
	if open(id) == nil {
		t.Error("a blocked import is no longer watched")
	}

	// A paused instance is not asked, and after seven days nobody is.
	inst.Enabled = false
	if _, err := instances.Update(ctx, testMasterKey(t), instanceID, *inst); err != nil {
		t.Fatal(err)
	}
	if open(id) != nil {
		t.Error("a paused instance is asked")
	}
	inst.Enabled = true
	if _, err := instances.Update(ctx, testMasterKey(t), instanceID, *inst); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE topic_deliveries SET completed_at = now() - interval '8 days' WHERE id = $1`, id)
	if open(id) != nil {
		t.Error("watched for more than seven days")
	}
	// The user asks again: a new watch that has forgotten the old result.
	var since time.Time
	if err := pool.QueryRow(ctx, `SELECT completed_at FROM topic_deliveries WHERE id = $1`, id).Scan(&since); err != nil {
		t.Fatal(err)
	}
	if ok, err := deliveries.SetImportHelp(ctx, id, since, 3, "TEST note"); err != nil || !ok {
		t.Fatalf("help = %v, %v", ok, err)
	}
	if err := deliveries.ReopenImport(ctx, topicID, uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Errorf("another user reopened the watch: %v", err)
	}
	if open(id) != nil {
		t.Error("another user's request opened the watch")
	}
	if err := deliveries.ReopenImport(ctx, topicID, owner); err != nil {
		t.Fatal(err)
	}
	if got := open(id); got == nil || got.State != domain.ImportPending || got.Detail != "" || got.HelpTries != 0 || got.HelpNote != "" || time.Since(got.Since) > time.Hour {
		t.Errorf("reopened import = %+v", got)
	}
	// An attempt of the old watch ends late.
	if ok, err := deliveries.SetImportHelp(ctx, id, since, 3, "TEST old"); err != nil || ok {
		t.Errorf("the old watch wrote its attempt into the new one: %v, %v", ok, err)
	}
	if ok, err := deliveries.SetImportHelp(ctx, id, open(id).Since, 2, "TEST note"); err != nil || !ok {
		t.Fatalf("help of the new watch = %v, %v", ok, err)
	}
	if got := open(id); got == nil || got.HelpTries != 2 || got.HelpNote != "TEST note" {
		t.Errorf("help = %+v", got)
	}
	if won, err := deliveries.SetImportResult(ctx, id, domain.ImportPending, domain.ImportBlocked, "TEST reason"); err != nil || !won {
		t.Fatalf("blocked again = %v, %v", won, err)
	}

	if won, err := deliveries.SetImportResult(ctx, id, domain.ImportBlocked, domain.ImportImported, "S01E01"); err != nil || !won {
		t.Fatalf("imported = %v, %v", won, err)
	}
	exec(`UPDATE topic_deliveries SET import_checked_at = NULL WHERE id = $1`, id)
	if open(id) != nil {
		t.Error("an imported delivery is still watched")
	}
	if err := deliveries.ReopenImport(ctx, topicID, owner); !errors.Is(err, ErrNotFound) {
		t.Errorf("an imported download was opened again: %v", err)
	}
}
