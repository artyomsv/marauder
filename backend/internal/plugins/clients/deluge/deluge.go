// Package deluge implements the Deluge torrent-client plugin.
//
// Deluge has two RPC surfaces:
//
//  1. The "deluged" daemon over a custom TCP RPC protocol on port 58846.
//     We do NOT use this — it requires a TLS handshake and a custom
//     length-prefixed protocol.
//
//  2. The Deluge Web UI ("deluge-web") which exposes a *JSON-RPC* layer
//     at `/json` on port 8112. This is what we target. The flow is:
//     a) POST {"method":"auth.login","params":["password"],"id":1}
//     b) Cookie: _session_id=...   (set by the response)
//     c) POST {"method":"web.connect","params":["<host_id>"],"id":2}
//     d) POST {"method":"core.add_torrent_magnet","params":[uri,opts],"id":3}
//
// Reference: https://deluge.readthedocs.io/en/latest/reference/web.html
package deluge

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"sync"
	"time"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

// Config is the user-supplied config for a Deluge web UI client.
type Config struct {
	URL      string `json:"url"` // e.g. http://deluge:8112
	Password string `json:"password"`
	// DownloadDir is the base save folder. A topic's category nests under it
	// (see registry.EffectiveDownloadDir); a topic's explicit DownloadDir
	// overrides both.
	DownloadDir string `json:"download_dir"`
}

type plugin struct {
	mu       sync.Mutex
	sessions map[string]*session
}

type session struct {
	client *http.Client
	idSeq  int
}

// Compile-time guarantee the plugin can remove torrents and name them.
var (
	_ registry.WithRemoval = (*plugin)(nil)
	_ registry.WithTitle   = (*plugin)(nil)
)

func init() {
	registry.RegisterClient(&plugin{sessions: map[string]*session{}})
}

func (p *plugin) Name() string        { return "deluge" }
func (p *plugin) DisplayName() string { return "Deluge" }

// TitlesOnAdd marks registry.WithTitle.
func (p *plugin) TitlesOnAdd() {}

func (p *plugin) ConfigSchema() map[string]any {
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"url":          map[string]any{"type": "string", "title": "Web URL", "format": "uri"},
			"password":     map[string]any{"type": "string", "title": "Password", "format": "password"},
			"download_dir": map[string]any{"type": "string", "title": "Base download folder (optional)"},
		},
		"required": []string{"url", "password"},
	}
}

func (p *plugin) Test(ctx context.Context, rawConfig []byte) error {
	var c Config
	if err := json.Unmarshal(rawConfig, &c); err != nil {
		return fmt.Errorf("bad config: %w", err)
	}
	if c.URL == "" || c.Password == "" {
		return errors.New("url and password are required")
	}
	_, err := p.session(ctx, c)
	return err
}

func (p *plugin) Add(ctx context.Context, rawConfig []byte, payload *domain.Payload, opts domain.AddOptions) error {
	var c Config
	if err := json.Unmarshal(rawConfig, &c); err != nil {
		return fmt.Errorf("bad config: %w", err)
	}
	s, err := p.session(ctx, c)
	if err != nil {
		return err
	}

	dlOpts := map[string]any{}
	if dir := registry.EffectiveDownloadDir(c.DownloadDir, opts.DownloadDir, opts.Category); dir != "" {
		dlOpts["download_location"] = dir
	}
	if opts.Paused {
		dlOpts["add_paused"] = true
	}
	if opts.Title != "" {
		// The display name only: file paths keep the torrent's own names.
		dlOpts["name"] = opts.Title
	}

	switch {
	case payload.MagnetURI != "":
		_, err = p.call(ctx, s, c.URL, "core.add_torrent_magnet", []any{payload.MagnetURI, dlOpts})
	case len(payload.TorrentFile) > 0:
		filename := payload.FileName
		if filename == "" {
			filename = "marauder.torrent"
		}
		b64 := base64.StdEncoding.EncodeToString(payload.TorrentFile)
		_, err = p.call(ctx, s, c.URL, "core.add_torrent_file", []any{filename, b64, dlOpts})
	default:
		return errors.New("empty payload")
	}
	if isAlreadyAdded(err) {
		return nil // the torrent is where it should be, so the delivery is done
	}
	return err
}

// isAlreadyAdded reports whether Deluge refused an add because it already has
// the torrent. Deluge 2.2.0 answers "Torrent already in session (<hash>)" for a
// file and for a magnet. This happens when a topic is deleted and added again.
func isAlreadyAdded(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "already in session")
}

// Remove implements registry.WithRemoval. Deluge keys torrents by their
// infohash (the torrent_id), so each hash maps directly to a
// core.remove_torrent(torrent_id, remove_data) call.
//
// Unlike qBittorrent/Transmission (which silently ignore unknown hashes),
// Deluge raises InvalidTorrentError for a torrent_id it no longer knows, which
// callOnce surfaces as an RPC error. We treat that as already-removed so the
// removal is idempotent. We also attempt every hash rather than aborting on the
// first failure, so one stale hash can't strand the rest of the batch; only a
// genuine RPC/transport error on at least one hash makes Remove fail.
func (p *plugin) Remove(ctx context.Context, rawConfig []byte, hashes []string, deleteData bool) error {
	if len(hashes) == 0 {
		return nil
	}
	var c Config
	if err := json.Unmarshal(rawConfig, &c); err != nil {
		return fmt.Errorf("bad config: %w", err)
	}
	s, err := p.session(ctx, c)
	if err != nil {
		return err
	}
	var failed []string
	for _, h := range hashes {
		if _, err := p.call(ctx, s, c.URL, "core.remove_torrent", []any{h, deleteData}); err != nil {
			if isUnknownTorrent(err) {
				continue // already gone — idempotent removal
			}
			failed = append(failed, h)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("deluge: failed to remove %d torrent(s): %v", len(failed), failed)
	}
	return nil
}

// isUnknownTorrent reports whether a Deluge RPC error means the torrent_id is no
// longer in the session (InvalidTorrentError). Such an error is benign for a
// removal — the desired end state (torrent gone) already holds.
func isUnknownTorrent(err error) bool {
	if err == nil {
		return false
	}
	m := strings.ToLower(err.Error())
	return strings.Contains(m, "invalidtorrent") ||
		strings.Contains(m, "not in session") ||
		strings.Contains(m, "unknown torrent")
}

func (p *plugin) session(ctx context.Context, c Config) (*session, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if s, ok := p.sessions[c.URL]; ok {
		return s, nil
	}
	jar, _ := cookiejar.New(nil)
	s := &session{client: &http.Client{Jar: jar, Timeout: 15 * time.Second}}

	// auth.login
	resp, err := p.callOnce(ctx, s, c.URL, "auth.login", []any{c.Password})
	if err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}
	loggedIn, _ := resp["result"].(bool)
	if !loggedIn {
		return nil, errors.New("deluge auth.login returned false")
	}

	// web.connected — if not, web.get_hosts + web.connect
	connResp, err := p.callOnce(ctx, s, c.URL, "web.connected", nil)
	if err == nil {
		if connected, _ := connResp["result"].(bool); !connected {
			hostsResp, herr := p.callOnce(ctx, s, c.URL, "web.get_hosts", nil)
			if herr == nil {
				if hosts, ok := hostsResp["result"].([]any); ok && len(hosts) > 0 {
					if firstHost, ok := hosts[0].([]any); ok && len(firstHost) > 0 {
						hostID := firstHost[0]
						_, _ = p.callOnce(ctx, s, c.URL, "web.connect", []any{hostID})
					}
				}
			}
		}
	}

	p.sessions[c.URL] = s
	return s, nil
}

// call is a thin convenience that locks p.mu only briefly to bump idSeq.
func (p *plugin) call(ctx context.Context, s *session, url, method string, params []any) (map[string]any, error) {
	return p.callOnce(ctx, s, url, method, params)
}

func (p *plugin) callOnce(ctx context.Context, s *session, url, method string, params []any) (map[string]any, error) {
	s.idSeq++
	if params == nil {
		params = []any{}
	}
	body, _ := json.Marshal(map[string]any{
		"method": method,
		"params": params,
		"id":     s.idSeq,
	})
	endpoint := strings.TrimRight(url, "/") + "/json"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("deluge status %d", resp.StatusCode)
	}
	// Fatal even when the bytes that arrived decode: a truncated answer (a
	// file list, say) would be taken for the whole one.
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read deluge response: %w", err)
	}
	var out map[string]any
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if eobj, ok := out["error"]; ok && eobj != nil {
		return nil, fmt.Errorf("deluge rpc error: %v", eobj)
	}
	return out, nil
}
