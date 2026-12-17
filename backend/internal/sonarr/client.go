// Package sonarr integrates Marauder with Sonarr: a typed API client plus a
// background poller that turns Sonarr grab-history records for supported
// forum trackers into auto-created Marauder topics. See issue #86.
package sonarr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Client is a typed Sonarr v3 API client. It only reads, except for
// RunManualImport.
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// NewClient builds a Sonarr client. The base URL's trailing slash is trimmed
// once so path joins are unambiguous.
func NewClient(baseURL, apiKey string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		apiKey:  strings.TrimSpace(apiKey),
		http: &http.Client{
			Timeout: timeout,
			// Refuse to follow redirects. The Sonarr URL is admin-supplied and
			// we make server-side requests to it, so following a redirect could
			// pivot the request to another internal host (SSRF). Sonarr's API
			// never redirects, so blocking is safe and a redirecting endpoint
			// fails cleanly as an unexpected status. A private-IP denylist is
			// intentionally NOT applied: Sonarr is normally reached on the
			// internal network (e.g. http://sonarr:8989, a private address by
			// design) and the config endpoint is admin-only.
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// SystemStatus is the subset of GET /api/v3/system/status used by the
// connection-test button.
type SystemStatus struct {
	Version  string `json:"version"`
	AppName  string `json:"appName"`
	Instance string `json:"instanceName"`
}

// HistoryRecord is one Sonarr history entry. Date and Data.NzbInfoURL drive
// polling; SourceTitle plus Data.TorrentInfoHash let tracker plugins preserve
// the exact quality/codec variant Sonarr grabbed.
type HistoryRecord struct {
	ID          int         `json:"id"`
	Date        time.Time   `json:"date"`
	EventType   string      `json:"eventType"`
	SourceTitle string      `json:"sourceTitle"`
	DownloadID  string      `json:"downloadId"`
	Series      *Series     `json:"series"`
	Episode     *Episode    `json:"episode"`
	Data        HistoryData `json:"data"`

	// ambiguousSeries is set by processRecords when the same topic was grabbed
	// for more than one series; Series is nil then.
	ambiguousSeries bool
}

// Series is the subset of a Sonarr series that identifies it.
type Series struct {
	ID         int    `json:"id"`
	TVDBID     int    `json:"tvdbId"`
	Title      string `json:"title"`
	Year       int    `json:"year"`
	SeriesType string `json:"seriesType"`
}

// Episode is the numbering of one episode.
type Episode struct {
	SeasonNumber  int `json:"seasonNumber"`
	EpisodeNumber int `json:"episodeNumber"`
}

// HistoryData is the nested data blob. NzbInfoURL is the tracker topic page
// (e.g. rutracker.org/forum/viewtopic.php?t=N) — the field the integration
// matches. Note: guid is deliberately NOT modelled — for Kinozal it is a
// download.php link, not the topic page.
type HistoryData struct {
	NzbInfoURL      string `json:"nzbInfoUrl"`
	Indexer         string `json:"indexer"`
	TorrentInfoHash string `json:"torrentInfoHash"`
	// Message is the reason of a failed or ignored download.
	Message string `json:"message"`
}

// SystemStatus fetches Sonarr's status, validating connectivity + API key.
func (c *Client) SystemStatus(ctx context.Context) (*SystemStatus, error) {
	var out SystemStatus
	if err := c.getJSON(ctx, "/api/v3/system/status", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GrabHistorySince returns grabbed-event history records strictly newer than
// `since`, in chronological (oldest-first) order so the caller's cursor
// advances monotonically.
//
// It uses Sonarr's /history/since endpoint — the purpose-built incremental
// sync API that returns every record on or after `since` in a single
// unpaginated response. This avoids the page-cap pitfall of a descending
// scan: a capped page walk would keep only the newest N records and let the
// cursor advance past the older, never-fetched grabs (silent topic loss),
// whereas /history/since hands back the whole window since the cursor.
func (c *Client) GrabHistorySince(ctx context.Context, since time.Time) ([]HistoryRecord, error) {
	q := url.Values{}
	q.Set("date", since.UTC().Format(time.RFC3339))
	q.Set("eventType", "1") // grabbed
	q.Set("includeSeries", "true")

	var records []HistoryRecord
	if err := c.getJSON(ctx, "/api/v3/history/since", q, &records); err != nil {
		return nil, err
	}

	// The endpoint is inclusive of `since`; keep only strictly-newer records so
	// the boundary grab isn't reprocessed on every tick.
	var out []HistoryRecord
	for _, rec := range records {
		if rec.Date.After(since) {
			out = append(out, rec)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out, nil
}

// pageSize is the page size for lists that Sonarr pages. A season pack has one
// record per episode, so one page is nearly always enough.
const pageSize = 1000

// getPages reads every page of a paged list.
func getPages[T any](ctx context.Context, c *Client, path string, q url.Values) ([]T, error) {
	q.Set("pageSize", strconv.Itoa(pageSize))
	var out []T
	for page := 1; ; page++ {
		q.Set("page", strconv.Itoa(page))
		var body struct {
			TotalRecords int `json:"totalRecords"`
			Records      []T `json:"records"`
		}
		if err := c.getJSON(ctx, path, q, &body); err != nil {
			return nil, err
		}
		out = append(out, body.Records...)
		if len(body.Records) == 0 || page*pageSize >= body.TotalRecords {
			return out, nil
		}
	}
}

// HistoryByDownloadID returns everything Sonarr recorded about one download.
// Sonarr stores a torrent's download id as the uppercase infohash and compares
// it exactly.
func (c *Client) HistoryByDownloadID(ctx context.Context, infohash string) ([]HistoryRecord, error) {
	return c.history(ctx, infohash, url.Values{"includeEpisode": {"true"}})
}

// GrabsByDownloadID returns all grab records of one download.
func (c *Client) GrabsByDownloadID(ctx context.Context, infohash string) ([]HistoryRecord, error) {
	records, err := c.history(ctx, infohash, url.Values{"eventType": {"1"}}) // grabbed
	if err != nil {
		return nil, err
	}
	// Repeated here: a server that ignored the filter would otherwise hand
	// back other records.
	return slices.DeleteFunc(records, func(r HistoryRecord) bool { return r.EventType != "grabbed" }), nil
}

func (c *Client) history(ctx context.Context, infohash string, q url.Values) ([]HistoryRecord, error) {
	q.Set("downloadId", strings.ToUpper(infohash))
	q.Set("includeSeries", "true")
	records, err := getPages[HistoryRecord](ctx, c, "/api/v3/history", q)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(records, func(r HistoryRecord) bool { return !strings.EqualFold(r.DownloadID, infohash) }), nil
}

// QueueItem is one entry of Sonarr's queue. A season pack has one entry per
// episode, and each carries the messages of the whole download.
type QueueItem struct {
	DownloadID            string          `json:"downloadId"`
	Title                 string          `json:"title"`
	TrackedDownloadStatus string          `json:"trackedDownloadStatus"`
	TrackedDownloadState  string          `json:"trackedDownloadState"`
	ErrorMessage          string          `json:"errorMessage"`
	StatusMessages        []StatusMessage `json:"statusMessages"`
}

// StatusMessage is a problem with the download (no Messages) or with the file
// named by Title.
type StatusMessage struct {
	Title    string   `json:"title"`
	Messages []string `json:"messages"`
}

// Queue returns the whole queue, also downloads Sonarr cannot match to a
// series.
func (c *Client) Queue(ctx context.Context) ([]QueueItem, error) {
	return getPages[QueueItem](ctx, c, "/api/v3/queue", url.Values{"includeUnknownSeriesItems": {"true"}})
}

// SeriesByTVDBID finds a series in the instance's library, nil when the
// library does not have it.
func (c *Client) SeriesByTVDBID(ctx context.Context, tvdbID int) (*Series, error) {
	q := url.Values{}
	q.Set("tvdbId", strconv.Itoa(tvdbID))
	var list []Series
	if err := c.getJSON(ctx, "/api/v3/series", q, &list); err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].TVDBID == tvdbID {
			return &list[i], nil
		}
	}
	return nil, nil
}

// ListSeries returns the instance's whole library.
func (c *Client) ListSeries(ctx context.Context) ([]Series, error) {
	var list []Series
	if err := c.getJSON(ctx, "/api/v3/series", nil, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// ParseResult is what Sonarr reads in a release title.
type ParseResult struct {
	Series  *Series        `json:"series"`
	Episode *ParsedEpisode `json:"parsedEpisodeInfo"`
	// Formats are the user's custom formats that match the title.
	Formats []CustomFormat `json:"customFormats"`
}

// CustomFormat is a rule of the user that scores releases.
type CustomFormat struct {
	Name string `json:"name"`
}

// ParsedEpisode is the numbering part of a ParseResult.
type ParsedEpisode struct {
	SeasonNumber   int   `json:"seasonNumber"`
	EpisodeNumbers []int `json:"episodeNumbers"`
	FullSeason     bool  `json:"fullSeason"`
	// Quality and Languages go back to Sonarr as it wrote them.
	Quality      json.RawMessage `json:"quality"`
	Languages    json.RawMessage `json:"languages"`
	ReleaseGroup string          `json:"releaseGroup"`
}

// Parse asks Sonarr how it reads a release title.
func (c *Client) Parse(ctx context.Context, title string) (*ParseResult, error) {
	q := url.Values{}
	q.Set("title", title)
	var out ParseResult
	if err := c.getJSON(ctx, "/api/v3/parse", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) getJSON(ctx context.Context, path string, q url.Values, out any) error {
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return c.do(ctx, http.MethodGet, path, nil, out)
}

func (c *Client) postJSON(ctx context.Context, path string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("sonarr: encode %s: %w", path, err)
	}
	return c.do(ctx, http.MethodPost, path, bytes.NewReader(body), out)
}

func (c *Client) do(ctx context.Context, method, pathQuery string, in io.Reader, out any) error {
	path, _, _ := strings.Cut(pathQuery, "?")
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+pathQuery, in)
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("sonarr: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return fmt.Errorf("sonarr: unauthorized (check API key)")
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return fmt.Errorf("sonarr: %s %s: unexpected status %d", method, path, resp.StatusCode)
	}

	// The largest answer is ListSeries: about 6 KB per series without artwork
	// (Sonarr 4.0.17), so this holds a library of several thousand.
	const maxBody = 64 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return fmt.Errorf("sonarr: read %s: %w", path, err)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("sonarr: decode %s: %w", path, err)
	}
	return nil
}
