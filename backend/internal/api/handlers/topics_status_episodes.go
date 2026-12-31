package handlers

import (
	"maps"
	"slices"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/releasetitle"
)

// packEpisodes returns the episodes a delivery holds when it is more than the
// one its label names. LostFilm answers every episode of an older season with
// the same season torrent: one infohash, so one delivery, labelled with the
// first episode. Nil means the label says it all, or the files are unknown.
func packEpisodes(d *domain.TopicDelivery) []int {
	if len(d.Files) == 0 {
		return nil
	}
	season, _, ok := releasetitle.FileEpisodes(d.Label, "")
	if !ok {
		return nil
	}
	seen := map[int]struct{}{}
	for _, file := range fullVideos(d.Files) {
		s, episodes, ok := releasetitle.FileEpisodes(file, d.Label)
		if !ok || s != season {
			continue
		}
		for _, e := range episodes {
			seen[e] = struct{}{}
		}
	}
	if len(seen) < 2 {
		return nil
	}
	return slices.Sorted(maps.Keys(seen))
}

// sampleShare is how many times smaller than the largest file of the torrent a
// file named "sample" must be to count as a preview.
const sampleShare = 5

// fullVideos returns the videos that can be a whole episode: not empty files
// and not previews. The word "sample" alone is not enough, since a series or
// an episode can be called that; a preview is also much smaller.
func fullVideos(files []domain.TorrentFile) []string {
	var largest int64
	for _, f := range files {
		largest = max(largest, f.Size)
	}
	return releasetitle.VideoFiles(slices.DeleteFunc(slices.Clone(files), func(f domain.TorrentFile) bool {
		return f.Size == 0 || (releasetitle.NamedSample(f.Path) && f.Size < largest/sampleShare)
	}))
}
