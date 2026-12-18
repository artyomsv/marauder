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

func seedSonarrInstance(t *testing.T, r *SonarrInstances, owner uuid.UUID) uuid.UUID {
	t.Helper()
	inst, err := r.Create(context.Background(), testMasterKey(t), domain.SonarrInstance{
		Name: "TEST-links", URL: "http://sonarr.invalid:8989", OwnerUserID: &owner,
		CleanupGraceDays: domain.SonarrCleanupDefaultDays, CleanupAction: domain.SonarrCleanupDelete,
	})
	if err != nil {
		t.Fatalf("seed instance: %v", err)
	}
	t.Cleanup(func() { _ = r.Delete(context.Background(), inst.ID) })
	return inst.ID
}

func TestSonarrLinksLifecycle(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	owner := seedUser(t, pool)
	instances, links := NewSonarrInstances(pool), NewSonarrLinks(pool)
	instanceID := seedSonarrInstance(t, instances, owner)
	topic := seedTopic(t, pool, owner, domain.TopicStatusActive, map[string]any{
		"source": "sonarr", domain.TopicExtraSonarrInfoHash: "abc", domain.TopicExtraSonarrSourceTitle: "TEST grab",
		domain.TopicExtraSonarrNormalizeTitle: "true",
	})
	manual := seedTopic(t, pool, owner, domain.TopicStatusActive, nil)
	noHash := seedTopic(t, pool, owner, domain.TopicStatusActive, map[string]any{"source": "sonarr"})
	ambiguous := seedTopic(t, pool, owner, domain.TopicStatusActive, map[string]any{
		"source": "sonarr", domain.TopicExtraSonarrInfoHash: "def", domain.TopicExtraSonarrAmbiguous: "true",
	})

	// The table is shared with other tests, so look for our own rows only.
	unlinked := func(exclude ...uuid.UUID) map[uuid.UUID]UnlinkedSonarrTopic {
		t.Helper()
		list, err := links.ListUnlinked(ctx, exclude, 1000)
		if err != nil {
			t.Fatal(err)
		}
		out := map[uuid.UUID]UnlinkedSonarrTopic{}
		for _, u := range list {
			out[u.TopicID] = u
		}
		return out
	}
	got := unlinked()
	want := UnlinkedSonarrTopic{TopicID: topic.ID, UserID: owner, Infohash: "abc", GrabbedTitle: "TEST grab", NormalizeTitle: true}
	if got[topic.ID] != want {
		t.Errorf("unlinked = %+v, want %+v", got[topic.ID], want)
	}
	plain := seedTopic(t, pool, owner, domain.TopicStatusActive, map[string]any{
		"source": "sonarr", domain.TopicExtraSonarrInfoHash: "fed",
	})
	if u, ok := unlinked()[plain.ID]; !ok || u.NormalizeTitle {
		t.Errorf("topic without a title choice = %+v, %v; want it listed with the choice off", u, ok)
	}
	if _, ok := got[manual.ID]; ok {
		t.Error("a topic added by hand was offered for linking")
	}
	if _, ok := got[noHash.ID]; ok {
		t.Error("a topic without a grabbed infohash was offered for linking")
	}
	if _, ok := got[ambiguous.ID]; ok {
		t.Error("a topic grabbed for two series was offered for linking")
	}
	if _, ok := unlinked(topic.ID)[topic.ID]; ok {
		t.Error("an excluded topic was returned")
	}

	if _, err := links.Get(ctx, topic.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get before Create: %v, want ErrNotFound", err)
	}
	// Every field is distinct, so a transposed column shows up.
	first := domain.SonarrLink{
		TopicID: topic.ID, InstanceID: instanceID,
		Series:       domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "anime"},
		GrabbedTitle: "TEST grab", GrabbedDownloadID: "ABC", NormalizeTitle: true,
	}
	if created, err := links.Create(ctx, &first); err != nil || !created {
		t.Fatalf("create = %v, %v", created, err)
	}
	other := first
	other.Series = domain.SonarrSeries{ID: 9, TVDBID: 900, Title: "TEST Other", Type: "daily"}
	if created, err := links.Create(ctx, &other); err != nil || created {
		t.Fatalf("second create = %v, %v; want no change", created, err)
	}
	stored, err := links.Get(ctx, topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.ValidatedAt.IsZero() {
		t.Error("validated_at was not set")
	}
	first.ValidatedAt = stored.ValidatedAt
	if *stored != first {
		t.Errorf("stored = %+v, want %+v", *stored, first)
	}
	if _, ok := unlinked()[topic.ID]; ok {
		t.Error("a linked topic is still offered for linking")
	}

	// A refresh with another TVDB id or instance must not change the row.
	if err := links.RefreshSeries(ctx, topic.ID, instanceID, other.Series); err != nil {
		t.Fatal(err)
	}
	readded := domain.SonarrSeries{ID: 42, TVDBID: 700, Title: "TEST Show (1970)", Year: 1971, Type: "standard"}
	if err := links.RefreshSeries(ctx, topic.ID, uuid.New(), readded); err != nil {
		t.Fatal(err)
	}
	if l, _ := links.Get(ctx, topic.ID); l == nil || l.Series != first.Series {
		t.Errorf("a refresh for another series or instance changed the link: %+v", l)
	}
	if err := links.RefreshSeries(ctx, topic.ID, instanceID, readded); err != nil {
		t.Fatal(err)
	}
	byTopic, err := links.ListForUser(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	if len(byTopic) != 1 || byTopic[topic.ID] == nil || byTopic[topic.ID].Series != readded {
		t.Errorf("ListForUser = %+v", byTopic)
	}

	// Only the owner changes the topic's title choice.
	if err := links.SetNormalizeTitle(ctx, topic.ID, uuid.New(), false); !errors.Is(err, ErrNotFound) {
		t.Errorf("another user set the title choice: %v", err)
	}
	if l, err := links.Get(ctx, topic.ID); err != nil || !l.NormalizeTitle {
		t.Errorf("title choice = %+v, %v; want it unchanged", l, err)
	}
	if err := links.SetNormalizeTitle(ctx, topic.ID, owner, false); err != nil {
		t.Fatal(err)
	}
	if l, err := links.Get(ctx, topic.ID); err != nil || l.NormalizeTitle {
		t.Errorf("title choice = %+v, %v; want off", l, err)
	}
	// The instance default starts off and round-trips.
	inst, err := instances.Get(ctx, testMasterKey(t), instanceID)
	if err != nil || inst.DefaultNormalizeTitle {
		t.Fatalf("new instance = %+v, %v; want the title default off", inst, err)
	}
	if inst.ImportHelp {
		t.Error("a new instance helps with imports without being asked")
	}
	inst.DefaultNormalizeTitle, inst.ImportHelp = true, true
	if got, err := instances.Update(ctx, testMasterKey(t), instanceID, *inst); err != nil || !got.DefaultNormalizeTitle || !got.ImportHelp {
		t.Errorf("updated instance = %+v, %v; want the title default and the import help on", got, err)
	}
	if l, err := links.Get(ctx, topic.ID); err != nil || l.NormalizeTitle {
		t.Errorf("the instance default changed an existing topic: %+v, %v", l, err)
	}

	if stale, err := links.ListStale(ctx, instanceID, time.Now().Add(-time.Hour), 10); err != nil || len(stale) != 0 {
		t.Errorf("fresh link listed as stale: %v, %v", stale, err)
	}
	if stale, err := links.ListStale(ctx, instanceID, time.Now().Add(time.Hour), 10); err != nil || len(stale) != 1 {
		t.Errorf("stale = %v, %v; want one", stale, err)
	}

	// Deleting the instance deletes its links and leaves the topic.
	if err := instances.Delete(ctx, instanceID); err != nil {
		t.Fatal(err)
	}
	if _, err := links.Get(ctx, topic.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("link survived its instance: %v", err)
	}
	reload(t, pool, topic.ID)
}

// The user's choice wins over every automatic link, and a removed link stays
// removed until the user picks a series again.
func TestSonarrLinksChosenByTheUser(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	owner := seedUser(t, pool)
	instances, links := NewSonarrInstances(pool), NewSonarrLinks(pool)
	instanceID := seedSonarrInstance(t, instances, owner)
	topic := seedTopic(t, pool, owner, domain.TopicStatusActive, map[string]any{
		"source": "sonarr", domain.TopicExtraSonarrInfoHash: "abc",
	})
	grabbed := domain.SonarrLink{
		TopicID: topic.ID, InstanceID: instanceID,
		Series:       domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "standard"},
		GrabbedTitle: "TEST grab", GrabbedDownloadID: "ABC",
	}
	if created, err := links.Create(ctx, &grabbed); err != nil || !created {
		t.Fatalf("create = %v, %v", created, err)
	}

	chosen := domain.SonarrLink{
		TopicID: topic.ID, InstanceID: instanceID, NormalizeTitle: true,
		Series: domain.SonarrSeries{ID: 9, TVDBID: 900, Title: "TEST Other", Year: 1971, Type: "anime"},
	}
	stranger := uuid.New()
	if err := links.Assign(ctx, stranger, &chosen); !errors.Is(err, ErrNotFound) {
		t.Errorf("another user assigned a series: %v", err)
	}
	if err := links.Detach(ctx, topic.ID, stranger); !errors.Is(err, ErrNotFound) {
		t.Errorf("another user removed the link: %v", err)
	}
	if l, err := links.Get(ctx, topic.ID); err != nil || l.Series != grabbed.Series {
		t.Fatalf("link = %+v, %v; want the grabbed one unchanged", l, err)
	}

	want := func(step string, want domain.SonarrLink) {
		t.Helper()
		l, err := links.Get(ctx, topic.ID)
		if err != nil {
			t.Fatalf("%s: %v", step, err)
		}
		want.ValidatedAt = l.ValidatedAt
		if *l != want {
			t.Errorf("%s: link = %+v, want %+v", step, *l, want)
		}
	}
	if err := links.Assign(ctx, owner, &chosen); err != nil {
		t.Fatal(err)
	}
	want("replaced", chosen)

	if err := links.Detach(ctx, topic.ID, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := links.Get(ctx, topic.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after Detach: %v, want ErrNotFound", err)
	}
	if list, err := links.ListForUser(ctx, owner); err != nil || len(list) != 0 {
		t.Errorf("ListForUser after Detach = %v, %v", list, err)
	}
	if stale, err := links.ListStale(ctx, instanceID, time.Now().Add(time.Hour), 10); err != nil || len(stale) != 0 {
		t.Errorf("ListStale after Detach = %v, %v", stale, err)
	}
	if err := links.SetNormalizeTitle(ctx, topic.ID, owner, true); !errors.Is(err, ErrNotFound) {
		t.Errorf("SetNormalizeTitle after Detach: %v", err)
	}
	if err := links.Detach(ctx, topic.ID, owner); !errors.Is(err, ErrNotFound) {
		t.Errorf("second Detach: %v", err)
	}
	// The marker must survive the instance it came from.
	if err := instances.Delete(ctx, instanceID); err != nil {
		t.Fatal(err)
	}
	instanceID = seedSonarrInstance(t, instances, owner)
	grabbed.InstanceID, chosen.InstanceID = instanceID, instanceID
	if created, err := links.Create(ctx, &grabbed); err != nil || created {
		t.Errorf("a later grab linked the topic again: %v, %v", created, err)
	}
	unlinked, err := links.ListUnlinked(ctx, nil, 1000)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range unlinked {
		if u.TopicID == topic.ID {
			t.Error("the backfill was offered a topic whose link was removed")
		}
	}

	if err := links.Assign(ctx, owner, &chosen); err != nil {
		t.Fatal(err)
	}
	want("assigned again", chosen)

	manual := seedTopic(t, pool, owner, domain.TopicStatusActive, nil)
	chosen.TopicID = manual.ID
	if err := links.Assign(ctx, owner, &chosen); err != nil {
		t.Errorf("assign to a topic added by hand: %v", err)
	}
}
