//go:build integration

package repo

import (
	"context"
	"slices"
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

	want := map[string]struct {
		stored []domain.TorrentFile
		read   []domain.TorrentFile
	}{
		"s01e01":              {files, files},
		"S02E01":              {files, files},
		"s03e01":              {nil, nil}, // a magnet: the list is unknown
		"s04e01":              {[]domain.TorrentFile{}, []domain.TorrentFile{}},
		"TEST release s01e01": {files, nil},
	}
	for label, w := range want {
		if _, err := deliveries.Record(ctx, &domain.TopicDelivery{TopicID: topic.ID, Infohash: uuid.NewString(), Label: label, Files: w.stored}); err != nil {
			t.Fatal(err)
		}
	}

	list, err := deliveries.ListForTopic(ctx, topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != len(want) {
		t.Fatalf("got %d deliveries, want %d", len(list), len(want))
	}
	for _, d := range list {
		if w := want[d.Label].read; !slices.Equal(d.Files, w) || (d.Files == nil) != (w == nil) {
			t.Errorf("%q: files = %#v, want %#v", d.Label, d.Files, w)
		}
		if d.Completed {
			t.Errorf("%q: completed before the download ended", d.Label)
		}
	}

	if _, err := deliveries.MarkCompleted(ctx, list[0].ID); err != nil {
		t.Fatal(err)
	}
	again, err := deliveries.ListForTopic(ctx, topic.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range again {
		if d.Completed != (d.ID == list[0].ID) {
			t.Errorf("%q: completed = %v", d.Label, d.Completed)
		}
	}
}
