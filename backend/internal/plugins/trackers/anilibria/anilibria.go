// Package anilibria implements a tracker plugin for AniLiberty, the
// successor of anilibria.tv.
//
// Every topic is checked through the AniLiberty v1 API (see aniliberty.go):
//
//  1. Parse accepts https://aniliberty.top/anime/releases/<alias>, the
//     older .../releases/release/<alias>/ form that redirects to it,
//     and the legacy https://anilibria.tv/release/<slug>.html form.
//  2. Check finds the release by alias, lists its torrents and picks one
//     variant (the Sonarr-grabbed one, else the topic's codec, else the
//     newest); its infohash is the change token.
//  3. Download returns that variant's magnet.
//
// The legacy anilibria.tv v3 API answers 410 Gone, so legacy topics are no
// longer read from it: their slug is the release alias on AniLiberty, and
// they take the same v1 path (issue #262). Existing topics keep working
// without being re-added.
package anilibria

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

const (
	pluginName  = "anilibria"
	displayName = "AniLiberty.top"
	userAgent   = "Marauder/0.4 (+https://marauder.cc)"
)

// urlPattern is host-agnostic; CanParse gates the captured host against the
// known + admin-configured domain allowlist (the SSRF barrier — see
// registry.DomainAllowed). It only governs the legacy anilibria.tv page
// URLs — the newer AniLiberty host (aniliberty.top) is matched separately
// by aniLibertyAlias and is out of scope for this domain override.
//
// The domain setting decides only which legacy page URLs are accepted. It
// does not move the API: AniLiberty's API host is fixed, and an
// api.<mirror>/v3 host built from it does not exist (issue #262).
var urlPattern = regexp.MustCompile(`^https?://(?:www\.)?([^/]+)/release/([^/]+?)\.html`)

var knownDomains = []string{"anilibria.tv"}

// Codec choices offered through registry.WithQuality. AniLiberty publishes
// most releases as an AVC and an HEVC torrent side by side; without a
// choice the newest one wins, and that can switch codec from one episode
// to the next (issue #262).
const (
	codecAVC  = "AVC"
	codecHEVC = "HEVC"
)

type plugin struct {
	httpClient        *http.Client
	aniLibertyAPIBase string
}

func init() {
	registry.RegisterTracker(&plugin{
		httpClient:        &http.Client{Timeout: 30 * time.Second},
		aniLibertyAPIBase: defaultAniLibertyAPIBase,
	})
}

func (p *plugin) Name() string        { return pluginName }
func (p *plugin) DisplayName() string { return displayName }

var (
	_ registry.WithDomains = (*plugin)(nil)
	_ registry.WithQuality = (*plugin)(nil)
)

// Domains implements registry.WithDomains; first entry is canonical.
func (p *plugin) Domains() []string { return knownDomains }

// Qualities implements registry.WithQuality. The "quality" is the video
// codec: it is the only axis on which AniLiberty's variants differ.
func (p *plugin) Qualities() []string { return []string{codecAVC, codecHEVC} }

// DefaultQuality implements registry.WithQuality. AVC plays on more devices.
func (p *plugin) DefaultQuality() string { return codecAVC }

func (p *plugin) CanParse(rawURL string) bool {
	if m := urlPattern.FindStringSubmatch(strings.TrimSpace(rawURL)); m != nil {
		return registry.DomainAllowed(pluginName, m[1], knownDomains)
	}
	_, ok := aniLibertyAlias(rawURL)
	return ok
}

// Parse seeds the default codec, so a topic created without a choice (the
// API, the Sonarr poller) does not follow whichever torrent is newest. An
// explicit quality from the creator overwrites it. Topics stored before
// this keep an empty value: Parse runs only at create time.
func (p *plugin) Parse(_ context.Context, rawURL string) (*domain.Topic, error) {
	if alias, ok := aniLibertyAlias(rawURL); ok {
		return &domain.Topic{
			TrackerName: pluginName,
			URL:         rawURL,
			DisplayName: "AniLiberty: " + alias,
			Extra: map[string]any{
				"provider": aniLibertyProvider,
				"alias":    alias,
				"quality":  codecAVC,
			},
		}, nil
	}
	m := urlPattern.FindStringSubmatch(strings.TrimSpace(rawURL))
	if m == nil {
		return nil, errors.New("not an anilibria release URL")
	}
	return &domain.Topic{
		TrackerName: pluginName,
		URL:         rawURL,
		DisplayName: "AniLiberty: " + m[2],
		Extra: map[string]any{
			"provider": aniLibertyProvider,
			"alias":    m[2],
			"slug":     m[2],
			"quality":  codecAVC,
		},
	}, nil
}

// Check reads the release from the AniLiberty v1 API, for current and
// legacy topics alike.
func (p *plugin) Check(ctx context.Context, topic *domain.Topic, _ *domain.TrackerCredential) (*domain.Check, error) {
	return p.checkAniLiberty(ctx, topic)
}

// Download returns the magnet of the variant Check selected.
func (p *plugin) Download(_ context.Context, _ *domain.Topic, check *domain.Check, _ *domain.TrackerCredential) (*domain.Payload, error) {
	return p.downloadAniLiberty(check)
}

func (p *plugin) fetch(ctx context.Context, target string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("anilibria GET %s -> %d", target, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}
