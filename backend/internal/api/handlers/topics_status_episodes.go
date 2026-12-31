package handlers

import (
	"slices"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/releasetitle"
)

// packEpisodes returns the episodes a delivery holds when it is more than the
// one its label names. LostFilm answers every episode of an older season with
// the same season torrent: one infohash, so one delivery, labelled with the
// first episode. Nil means the label says it all, or the files are unknown.
func packEpisodes(d *domain.TopicDelivery) []int {
	if len(d.Files) < 2 {
		return nil
	}
	season, _, ok := releasetitle.FileEpisodes(d.Label, "")
	if !ok {
		return nil
	}
	var out []int
	for _, file := range releasetitle.VideoFiles(d.Files) {
		if s, episodes, ok := releasetitle.FileEpisodes(file, d.Label); ok && s == season {
			out = append(out, episodes...)
		}
	}
	slices.Sort(out)
	out = slices.Compact(out)
	if len(out) < 2 {
		return nil
	}
	return out
}
