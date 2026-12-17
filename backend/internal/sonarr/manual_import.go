package sonarr

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// ImportFile is a video file of a finished download as Sonarr sees it.
type ImportFile struct {
	ID           int64       `json:"id"`
	Path         string      `json:"path"`
	RelativePath string      `json:"relativePath"`
	FolderName   string      `json:"folderName"`
	Size         int64       `json:"size"`
	IndexerFlags int         `json:"indexerFlags"`
	ReleaseType  string      `json:"releaseType"`
	Rejections   []Rejection `json:"rejections"`
}

// Rejection is a reason why Sonarr would not import a file.
type Rejection struct {
	Reason string `json:"reason"`
}

func (f ImportFile) rejectedAsSample() bool {
	return slices.ContainsFunc(f.Rejections, func(r Rejection) bool { return strings.EqualFold(r.Reason, "Sample") })
}

// namedSample reports the word "sample" in the file's name or folders.
func (f ImportFile) namedSample() bool {
	words := strings.FieldsFunc(strings.ToLower(f.RelativePath), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return slices.Contains(words, "sample") || slices.Contains(words, "samples")
}

// ImportAssignment says what a file is. The same shape asks Sonarr for its
// rejections and, in a command, imports the file.
type ImportAssignment struct {
	ID           int64           `json:"id"`
	Path         string          `json:"path"`
	FolderName   string          `json:"folderName,omitempty"`
	SeriesID     int             `json:"seriesId"`
	SeasonNumber int             `json:"seasonNumber"`
	EpisodeIDs   []int           `json:"episodeIds"`
	Quality      json.RawMessage `json:"quality"`
	Languages    json.RawMessage `json:"languages"`
	ReleaseGroup string          `json:"releaseGroup"`
	IndexerFlags int             `json:"indexerFlags"`
	ReleaseType  string          `json:"releaseType"`
	DownloadID   string          `json:"downloadId"`
}

// SeriesEpisode is an episode of a series in the library.
type SeriesEpisode struct {
	ID            int `json:"id"`
	SeasonNumber  int `json:"seasonNumber"`
	EpisodeNumber int `json:"episodeNumber"`
	EpisodeFileID int `json:"episodeFileId"`
}

// EpisodeFile is a file in the library.
type EpisodeFile struct {
	ID   int   `json:"id"`
	Size int64 `json:"size"`
}

// Episodes returns all episodes of a series.
func (c *Client) Episodes(ctx context.Context, seriesID int) ([]SeriesEpisode, error) {
	var out []SeriesEpisode
	err := c.getJSON(ctx, "/api/v3/episode", url.Values{"seriesId": {strconv.Itoa(seriesID)}}, &out)
	return out, err
}

// EpisodeFiles returns the library files of a series.
func (c *Client) EpisodeFiles(ctx context.Context, seriesID int) ([]EpisodeFile, error) {
	var out []EpisodeFile
	err := c.getJSON(ctx, "/api/v3/episodefile", url.Values{"seriesId": {strconv.Itoa(seriesID)}}, &out)
	return out, err
}

// ImportFiles returns the video files of a download, also those Sonarr would
// not import.
func (c *Client) ImportFiles(ctx context.Context, infohash string) ([]ImportFile, error) {
	var out []ImportFile
	err := c.getJSON(ctx, "/api/v3/manualimport", url.Values{
		"downloadId": {strings.ToUpper(infohash)}, "filterExistingFiles": {"false"},
	}, &out)
	return out, err
}

// CheckAssignments asks Sonarr for its rejections when the files are what the
// assignments say. It imports nothing.
func (c *Client) CheckAssignments(ctx context.Context, list []ImportAssignment) ([]ImportFile, error) {
	var out []ImportFile
	err := c.postJSON(ctx, "/api/v3/manualimport", list, &out)
	return out, err
}

// RunManualImport imports the files as assigned. Sonarr's command imports also
// files it rejected (measured on 4.0.17), so callers pass only files that
// CheckAssignments returned without a rejection. The "auto" mode keeps Sonarr's
// own copy and hardlink settings and does not move a torrent that seeds.
func (c *Client) RunManualImport(ctx context.Context, list []ImportAssignment) error {
	return c.postJSON(ctx, "/api/v3/command", map[string]any{
		"name": "ManualImport", "importMode": "auto", "files": list,
	}, &struct{}{})
}
