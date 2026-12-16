// Package qbittorrent implements the qBittorrent WebUI API v2 client plugin.
//
// Reference: https://github.com/qbittorrent/qBittorrent/wiki/WebUI-API-(qBittorrent-4.1)
//
// The plugin supports both magnet URIs and raw .torrent files via
// /api/v2/torrents/add (multipart form).
package qbittorrent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/infohash"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

// Config is the user-provided config for a qBittorrent client.
type Config struct {
	URL      string `json:"url"` // e.g. http://qbittorrent:8080
	Username string `json:"username"`
	Password string `json:"password"`
	// DownloadDir is the base save folder. A topic's category nests under it
	// (see registry.EffectiveDownloadDir); a topic's explicit DownloadDir
	// overrides both.
	DownloadDir string `json:"download_dir"`
}

type plugin struct {
	mu       sync.Mutex
	sessions map[string]*session // keyed by Config.URL
}

type session struct {
	client    *http.Client
	cfg       Config
	loggedIn  bool
	expiresAt time.Time
}

// Compile-time guarantee the plugin reports live status, lists categories, and
// can remove torrents.
var (
	_ registry.WithStatus     = (*plugin)(nil)
	_ registry.WithCategories = (*plugin)(nil)
	_ registry.WithRemoval    = (*plugin)(nil)
	_ registry.WithTitle      = (*plugin)(nil)
)

func init() {
	registry.RegisterClient(&plugin{sessions: map[string]*session{}})
}

func (p *plugin) Name() string        { return "qbittorrent" }
func (p *plugin) DisplayName() string { return "qBittorrent" }

// TitlesOnAdd marks registry.WithTitle.
func (p *plugin) TitlesOnAdd() {}

func (p *plugin) ConfigSchema() map[string]any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"url":          map[string]any{"type": "string", "format": "uri", "title": "URL"},
			"username":     map[string]any{"type": "string", "title": "Username"},
			"password":     map[string]any{"type": "string", "title": "Password", "format": "password"},
			"download_dir": map[string]any{"type": "string", "title": "Base download folder (optional)"},
		},
		"required": []string{"url", "username", "password"},
	}
}

func (p *plugin) Test(ctx context.Context, rawConfig []byte) error {
	var cfg Config
	if err := json.Unmarshal(rawConfig, &cfg); err != nil {
		return fmt.Errorf("bad config: %w", err)
	}
	if cfg.URL == "" {
		return errors.New("url is required")
	}
	s, err := p.session(ctx, cfg)
	if err != nil {
		return err
	}
	// Ping /api/v2/app/version
	resp, err := s.client.Get(strings.TrimRight(cfg.URL, "/") + "/api/v2/app/version")
	if err != nil {
		return fmt.Errorf("ping qbit: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d from version endpoint", resp.StatusCode)
	}
	return nil
}

func (p *plugin) Add(ctx context.Context, rawConfig []byte, payload *domain.Payload, opts domain.AddOptions) error {
	var cfg Config
	if err := json.Unmarshal(rawConfig, &cfg); err != nil {
		return fmt.Errorf("bad config: %w", err)
	}
	s, err := p.session(ctx, cfg)
	if err != nil {
		return err
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	switch {
	case payload.MagnetURI != "":
		_ = mw.WriteField("urls", payload.MagnetURI)
	case len(payload.TorrentFile) > 0:
		fw, err := mw.CreateFormFile("torrents", nonEmpty(payload.FileName, "file.torrent"))
		if err != nil {
			return err
		}
		if _, err := io.Copy(fw, bytes.NewReader(payload.TorrentFile)); err != nil {
			return err
		}
	default:
		return errors.New("empty payload (no magnet and no torrent file)")
	}
	if dir := registry.EffectiveDownloadDir(cfg.DownloadDir, opts.DownloadDir, opts.Category); dir != "" {
		_ = mw.WriteField("savepath", dir)
	}
	// Also set the native qBittorrent category (issue #75). The category is
	// already folded into the save path above, but tools like Sonarr discover
	// completed torrents by qBittorrent category, not by folder — so the label
	// must be set explicitly too. Derive it from the same SanitizeCategory used
	// for the save path so the label and the folder segment can never diverge.
	if category := registry.SanitizeCategory(opts.Category); category != "" {
		_ = mw.WriteField("category", category)
	}
	if opts.Paused {
		// qBittorrent 5.0 renamed this field to "stopped". Send both: each
		// version reads its own name and ignores the other.
		_ = mw.WriteField("paused", "true")
		_ = mw.WriteField("stopped", "true")
	}
	if opts.Title != "" {
		// The display name only: file paths keep the torrent's own names.
		_ = mw.WriteField("rename", opts.Title)
	}
	_ = mw.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(cfg.URL, "/")+"/api/v2/torrents/add", &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("add torrent: %w", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	respBody := strings.TrimSpace(string(b))

	// A non-2xx that is NOT the duplicate-conflict signal is a hard transport
	// error (auth, server fault, ...). 409 Conflict is handled below as a
	// possible duplicate.
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusConflict {
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, respBody)
	}

	// Decide whether qBittorrent accepted the add. The contract is
	// version-dependent:
	//   - legacy: 200 "Ok." (success) / 200 "Fails." (rejection).
	//   - newer:  200 with a JSON summary, e.g.
	//     {"added_torrent_ids":[..],"failure_count":0,"pending_count":0,"success_count":1}.
	//   - duplicate: 409 Conflict (newer) or 200 "Fails." (e.g. 5.1.4) when the
	//     infohash is already present.
	// The JSON path is parsed precisely so the field name "failure_count" is not
	// mistaken for a "fail" rejection (regression guard, #60).
	accepted := false
	switch {
	case resp.StatusCode == http.StatusConflict:
		// Duplicate signal — leave accepted=false so the presence check below runs.
	case strings.HasPrefix(respBody, "{"):
		var summary struct {
			SuccessCount int `json:"success_count"`
			FailureCount int `json:"failure_count"`
			PendingCount int `json:"pending_count"`
		}
		if err := json.Unmarshal([]byte(respBody), &summary); err == nil {
			accepted = summary.FailureCount == 0 && (summary.SuccessCount > 0 || summary.PendingCount > 0)
		} else {
			// Unparseable JSON: fall back to the legacy string contract.
			accepted = !strings.Contains(strings.ToLower(respBody), "fails")
		}
	default:
		// Legacy string contract: anything that isn't "fails" is success.
		accepted = !strings.Contains(strings.ToLower(respBody), "fails")
	}
	if accepted {
		return nil
	}

	// qBittorrent rejected the add. The probe below runs for ANY rejection
	// signal (409, "Fails.", or a JSON failure), not only 409: if the payload's
	// infohash is already present, the rejection is a duplicate and the delivery
	// is effectively done — treat it as an idempotent success (issue #76).
	// Otherwise it is a genuine failure (bad torrent, server problem) and must
	// surface as an error.
	if p.alreadyPresent(ctx, rawConfig, payload) {
		return nil
	}
	if resp.StatusCode == http.StatusConflict {
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, respBody)
	}
	return fmt.Errorf("qbittorrent rejected torrent: %s", respBody)
}

// alreadyPresent reports whether the payload's infohash is already known to
// qBittorrent. It makes a rejected /torrents/add idempotent: qBittorrent
// rejects a duplicate add (via 409, "Fails.", or a JSON failure depending on
// version), but the torrent is in fact present, so the delivery is done
// (issue #76). Fail-closed: if the infohash cannot be derived or the status
// query fails, it returns false so a genuine rejection is never swallowed.
func (p *plugin) alreadyPresent(ctx context.Context, rawConfig []byte, payload *domain.Payload) bool {
	ih, err := infohash.FromPayload(payload.MagnetURI, payload.TorrentFile)
	if err != nil || ih == "" {
		return false
	}
	// Status filters server-side via /torrents/info?hashes=<ih>, so a non-empty
	// result means this exact infohash is present; we deliberately rely on that
	// filter rather than re-matching the returned hash here.
	statuses, err := p.Status(ctx, rawConfig, []string{ih})
	if err != nil {
		return false
	}
	return len(statuses) > 0
}

// Status implements registry.WithStatus. It queries
// /api/v2/torrents/info filtered to the requested infohashes and maps
// qBittorrent's native state strings onto Marauder's normalised vocabulary.
func (p *plugin) Status(ctx context.Context, rawConfig []byte, hashes []string) ([]registry.TorrentStatus, error) {
	if len(hashes) == 0 {
		return nil, nil
	}
	var cfg Config
	if err := json.Unmarshal(rawConfig, &cfg); err != nil {
		return nil, fmt.Errorf("bad config: %w", err)
	}
	s, err := p.session(ctx, cfg)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(cfg.URL, "/") + "/api/v2/torrents/info?hashes=" +
		url.QueryEscape(strings.Join(hashes, "|"))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("qbit status: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("qbit status %d: %s", resp.StatusCode, string(b))
	}
	var list []struct {
		Hash     string  `json:"hash"`
		Progress float64 `json:"progress"`
		State    string  `json:"state"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, fmt.Errorf("decode qbit info: %w", err)
	}
	out := make([]registry.TorrentStatus, 0, len(list))
	for _, it := range list {
		out = append(out, registry.TorrentStatus{
			Hash:        strings.ToLower(it.Hash),
			PercentDone: it.Progress,
			State:       qbitState(it.State),
		})
	}
	return out, nil
}

// Categories implements registry.WithCategories. It queries
// /api/v2/torrents/categories — qBittorrent returns a JSON object keyed by
// category name, e.g. {"TV":{"name":"TV","savePath":"/downloads/tv"}} — and
// returns the category names sorted. Nested categories ("TV/Anime") arrive as
// slash-joined names and are kept verbatim (valid path-segment values).
func (p *plugin) Categories(ctx context.Context, rawConfig []byte) ([]string, error) {
	var cfg Config
	if err := json.Unmarshal(rawConfig, &cfg); err != nil {
		return nil, fmt.Errorf("bad config: %w", err)
	}
	s, err := p.session(ctx, cfg)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(cfg.URL, "/") + "/api/v2/torrents/categories"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("qbit categories: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("qbit categories %d: %s", resp.StatusCode, string(b))
	}
	var m map[string]struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, fmt.Errorf("decode qbit categories: %w", err)
	}
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	// Case-insensitive sort so the dropdown reads naturally regardless of the
	// casing qBittorrent reports (e.g. "anime" doesn't sort after "Movies").
	sort.Slice(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	return names, nil
}

// Remove implements registry.WithRemoval. It calls /api/v2/torrents/delete
// with the pipe-joined hashes and deleteFiles=true|false. qBittorrent silently
// ignores hashes it no longer knows, so the call is idempotent.
func (p *plugin) Remove(ctx context.Context, rawConfig []byte, hashes []string, deleteData bool) error {
	if len(hashes) == 0 {
		return nil
	}
	var cfg Config
	if err := json.Unmarshal(rawConfig, &cfg); err != nil {
		return fmt.Errorf("bad config: %w", err)
	}
	s, err := p.session(ctx, cfg)
	if err != nil {
		return err
	}
	form := url.Values{
		"hashes":      {strings.Join(hashes, "|")},
		"deleteFiles": {strconv.FormatBool(deleteData)},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(cfg.URL, "/")+"/api/v2/torrents/delete", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("remove torrent: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("qbit remove status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}

// qbitState maps a qBittorrent native state string to the normalised
// lifecycle vocabulary. See the WebUI API torrent-management docs for the
// full state list.
func qbitState(state string) string {
	switch state {
	case "error", "missingFiles":
		return registry.StateError
	case "uploading", "stalledUP", "forcedUP":
		return registry.StateSeeding
	case "pausedUP", "pausedDL", "stoppedUP", "stoppedDL":
		return registry.StateStopped
	case "queuedUP", "queuedDL":
		return registry.StateQueued
	case "checkingUP", "checkingDL", "checkingResumeData", "allocating", "moving":
		return registry.StateChecking
	case "downloading", "metaDL", "forcedDL", "stalledDL":
		return registry.StateDownloading
	default:
		return registry.StateUnknown
	}
}

// session returns a logged-in session, logging in if necessary.
func (p *plugin) session(ctx context.Context, cfg Config) (*session, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if s, ok := p.sessions[cfg.URL]; ok && s.loggedIn && time.Now().Before(s.expiresAt) {
		return s, nil
	}

	jar, _ := cookiejar.New(nil)
	s := &session{
		client: &http.Client{Jar: jar, Timeout: 15 * time.Second},
		cfg:    cfg,
	}
	form := url.Values{"username": {cfg.Username}, "password": {cfg.Password}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(cfg.URL, "/")+"/api/v2/auth/login", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", cfg.URL)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !loginSucceeded(resp.StatusCode, body) {
		return nil, fmt.Errorf("login failed: status=%d body=%q", resp.StatusCode, string(body))
	}
	s.loggedIn = true
	s.expiresAt = time.Now().Add(10 * time.Minute)
	p.sessions[cfg.URL] = s
	return s, nil
}

// loginSucceeded reports whether a /api/v2/auth/login response indicates a
// successful authentication. qBittorrent changed its contract across versions:
//   - <=5.1.x: 200 OK with body "Ok." (and "Fails." on bad credentials)
//   - >=5.2.x: 204 No Content with an empty body
//
// Both are accepted; everything else (including a 204 carrying an unexpected
// body) is treated as a failure. See issue #38.
func loginSucceeded(status int, body []byte) bool {
	trimmed := strings.TrimSpace(string(body))
	switch status {
	case http.StatusNoContent:
		return trimmed == ""
	case http.StatusOK:
		return strings.EqualFold(trimmed, "ok.")
	default:
		return false
	}
}

func nonEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
