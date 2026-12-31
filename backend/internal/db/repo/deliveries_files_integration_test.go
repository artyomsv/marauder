//go:build integration

package repo

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// Only an episode-labelled delivery carries its files: the SQL CASE decides it,
// so a mock cannot check it.
func TestListForTopic_FilesOnlyForEpisodeLabels(t *testing.T) {
	pool := integrationPool(t)
	ctx := context.Background()
	deliveries := NewDeliveries(pool)
	topic := seedTopic(t, pool, seedUser(t, pool), domain.TopicStatusActive, nil)
	files := []domain.TorrentFile{{Path: "TEST.S01E01.mkv", Size: 1}, {Path: "TEST.S01E02.mkv", Size: 1}}

	want := map[string]int{"s01e01": 2, "S02E01": 2, "TEST release s01e01": 0}
	for label := range want {
		if _, err := deliveries.Record(ctx, &domain.TopicDelivery{TopicID: topic.ID, Infohash: uuid.NewString(), Label: label, Files: files}); err != nil {
			t.Fatal(err)
		}
	}
	// A magnet has no known list.
	if _, err := deliveries.Record(ctx, &domain.TopicDelivery{TopicID: topic.ID, Infohash: uuid.NewString(), Label: "s03e01"}); err != nil {
		t.Fatal(err)
	}
	want["s03e01"] = 0

	list, err := deliveries.ListForTopic(ctx, topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != len(want) {
		t.Fatalf("got %d deliveries, want %d", len(list), len(want))
	}
	for _, d := range list {
		if len(d.Files) != want[d.Label] {
			t.Errorf("%q: %d files, want %d", d.Label, len(d.Files), want[d.Label])
		}
	}
}
