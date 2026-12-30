package lostfilm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/rs/zerolog/log"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/plugins/captchalogin"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
	"github.com/artyomsv/marauder/backend/internal/plugins/trackers/forumcommon"
)

// pluginName / displayName / defaultDomain are the canonical identifiers
// for this plugin. pluginName is the registry key the rest of the
// codebase looks up; displayName is the human-readable form for the UI;
// defaultDomain is the production hostname every URL is built against.
const (
	pluginName    = "lostfilm"
	displayName   = "LostFilm.tv"
	defaultDomain = "www.lostfilm.tv"

	// userAgent intentionally identifies Marauder honestly. LostFilm
	// does not bot-block the public series page, and per-tracker UA
	// spoofing would be inconsistent with the rest of the plugin
	// catalog.
	userAgent = "Marauder/1.1 (+https://marauder.cc)"
)

// urlPattern is host-agnostic; CanParse gates the captured host against the
// known + admin-configured domain allowlist (the SSRF barrier — see
// registry.DomainAllowed). Group 1 is the host, group 2 is the slug.
// The slug stops at ? and #: a shared link such as /series/sample-series?ref=sq must
// not put "/seasons" inside the query, where the site ignores it and serves
// the landing page with only the newest episodes.
var urlPattern = regexp.MustCompile(`^https?://(?:www\.)?([^/]+)/series/([^/?#]+)/?`)

// knownDomains is the compiled-in set of LostFilm mirrors. Combined with
// admin-configured custom domains (via the resolver) it forms the runtime
// host allowlist for the plugin.
//
// lostfilm.win was dropped on 2026-08-03: it still resolves and its nginx
// answers 200, but with a zero-byte body, and any real path ("/series/")
// closes the connection ("Empty reply from server"). A host that answers
// without serving is a rotation trap — every check would fail there while
// looking reachable.
var knownDomains = []string{"www.lostfilm.tv", "lostfilm.tv", "lostfilm.run"}

// effectiveDomain resolves the domain every request is built against:
// a test-injected p.domain wins (httptest servers), then the admin-
// configured active domain, then the compiled default.
func (p *plugin) effectiveDomain() string {
	if p.domain != defaultDomain {
		return p.domain
	}
	if d := registry.ActiveDomain(pluginName); d != "" {
		return d
	}
	return p.domain
}

// captchaConfig is the LostFilm-specific configuration for the shared
// interactive captcha-login engine. LostFilm's login endpoint is the
// ajaxik users handler, and its captcha image is served by
// simple_captcha.php on the same host.
func (p *plugin) captchaConfig() captchalogin.Config {
	base := "https://" + p.effectiveDomain()
	return captchalogin.Config{
		LoginURL:    base + "/ajaxik.users.php",
		CaptchaURL:  base + "/simple_captcha.php",
		CookieNames: []string{"lf_session"},
		BuildForm: func(c *domain.TrackerCredential, answer string, needCaptcha bool) url.Values {
			nc := "0"
			if needCaptcha {
				nc = "1"
			}
			return url.Values{
				"act": {"users"}, "type": {"login"},
				"mail": {c.Username}, "pass": {string(c.SecretEnc)},
				"rem": {"1"}, "need_captcha": {nc}, "captcha": {answer},
			}
		},
		Classify: classifyLostfilmLogin,
	}
}

// classifyLostfilmLogin maps LostFilm's ajaxik JSON to an Outcome. It
// parses the JSON rather than substring-matching so a multi-digit error
// code (e.g. {"error":40}) is not mistaken for the captcha-specific
// error 4 — that misclassification would loop the user on a captcha.
// Success is parsed as `any` because LostFilm returns either
// {"success":true} or a user object; non-nil means logged in.
func classifyLostfilmLogin(body []byte) (outcome captchalogin.Outcome) {
	// Debug-only: log the classified outcome + the raw ajaxik response so
	// login failures are diagnosable. The body carries only the username +
	// result flags ({"name":...,"success":true} / {"error":N} /
	// {"need_captcha":true}); the password is never echoed and the
	// lf_session cookie travels in a Set-Cookie header, not the body — so
	// no secret is logged. Capped to keep an unexpected HTML error page
	// from flooding the log.
	defer func() {
		b := body
		if len(b) > 300 {
			b = b[:300]
		}
		log.Debug().Str("plugin", pluginName).Str("step", "classify").
			Int("outcome", int(outcome)).Str("body", string(b)).
			Msg("login response classified")
	}()
	var r struct {
		Success     any  `json:"success"`
		Error       *int `json:"error"`
		NeedCaptcha bool `json:"need_captcha"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return captchalogin.OutcomeFailed
	}
	switch {
	case r.Error != nil && *r.Error == 4:
		return captchalogin.OutcomeWrongCaptcha
	case r.NeedCaptcha:
		return captchalogin.OutcomeNeedCaptcha
	case r.Success != nil:
		return captchalogin.OutcomeSuccess
	default:
		return captchalogin.OutcomeFailed
	}
}

// BeginLogin implements registry.WithInteractiveLogin.
func (p *plugin) BeginLogin(ctx context.Context, creds *domain.TrackerCredential) (*registry.LoginChallenge, registry.SessionCookies, error) {
	return p.eng().Begin(ctx, creds)
}

// CompleteLogin implements registry.WithInteractiveLogin.
func (p *plugin) CompleteLogin(ctx context.Context, challengeID, answer string) (registry.SessionCookies, error) {
	return p.eng().Complete(ctx, challengeID, answer)
}

// RefreshChallenge implements registry.WithInteractiveLogin.
func (p *plugin) RefreshChallenge(ctx context.Context, challengeID string) (*registry.LoginChallenge, error) {
	return p.eng().Refresh(ctx, challengeID)
}

// Login implements registry.WithCredentials. LostFilm logins go through
// the interactive captcha flow (BeginLogin / CompleteLogin), which
// persists the harvested session cookies into creds.SessionEnc. Login
// therefore no longer POSTs credentials: it rehydrates the stored
// cookies into the per-user session jar and confirms they are still
// valid via Verify. A missing or dead session surfaces as
// registry.ErrSessionExpired so the caller can re-run the captcha flow.
func (p *plugin) Login(ctx context.Context, creds *domain.TrackerCredential) error {
	if creds == nil || len(creds.SessionEnc) == 0 {
		return fmt.Errorf("lostfilm: no stored session; add the account via the captcha login flow: %w", registry.ErrSessionExpired)
	}
	var cookies map[string]string
	if err := json.Unmarshal(creds.SessionEnc, &cookies); err != nil {
		return fmt.Errorf("lostfilm: corrupt stored session: %w", registry.ErrSessionExpired)
	}
	sess := p.sessions.GetOrCreate(forumcommon.SessionKey(pluginName, creds.UserID.String()), userAgent)
	if p.transport != nil {
		sess.Client.Transport = p.transport
	}
	// effectiveDomain is a trusted host (test override, admin-configured
	// active domain, or the compiled default); parse cannot fail.
	u, _ := url.Parse("https://" + p.effectiveDomain() + "/")
	jarCookies := make([]*http.Cookie, 0, len(cookies))
	for name, val := range cookies {
		jarCookies = append(jarCookies, &http.Cookie{Name: name, Value: val})
	}
	sess.Client.Jar.SetCookies(u, jarCookies)
	ok, err := p.Verify(ctx, creds)
	if err != nil {
		return fmt.Errorf("lostfilm: session validation: %w", err)
	}
	if !ok {
		return fmt.Errorf("lostfilm: stored session no longer valid; re-run the captcha login flow: %w", registry.ErrSessionExpired)
	}
	sess.LoggedIn = true
	return nil
}

// Verify implements registry.WithCredentials.
//
// Approach: hit /my and rely on TWO signals:
//
//  1. The FINAL request URL after redirect-following. LostFilm
//     redirects /my to a login page when the session is dead. Go's
//     http.Client follows redirects by default, so resp.Request.URL
//     reflects the final destination — if its path contains "login"
//     we know the session is gone, no body parsing required.
//  2. As a positive secondary check, the response body should mention
//     "logout" somewhere (the authenticated nav has a logout
//     link/button in some form). This is a loose check on purpose:
//     LostFilm's markup has changed multiple times and a stricter
//     pattern (`href="/logout"`) was empirically too narrow — the
//     real anchor varies between `href="//www.lostfilm.tv/logout"`,
//     `href="/logout/"`, button-style links, JS-driven menus, etc.
func (p *plugin) Verify(ctx context.Context, creds *domain.TrackerCredential) (bool, error) {
	sess := p.sessions.GetOrCreate(forumcommon.SessionKey(pluginName, creds.UserID.String()), userAgent)
	if p.transport != nil {
		sess.Client.Transport = p.transport
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+p.effectiveDomain()+"/my", nil)
	if err != nil {
		return false, fmt.Errorf("lostfilm verify: build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := sess.Client.Do(req)
	if err != nil {
		return false, fmt.Errorf("lostfilm verify: %w", err)
	}
	defer resp.Body.Close()

	// Signal 1: were we redirected to a login page?
	if resp.Request != nil && resp.Request.URL != nil {
		finalPath := strings.ToLower(resp.Request.URL.Path)
		if strings.Contains(finalPath, "login") {
			log.Debug().Str("plugin", pluginName).Str("step", "verify").
				Str("final_url", resp.Request.URL.String()).
				Msg("verify failed: redirected to login")
			return false, nil
		}
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 32*1024))
	if err != nil {
		return false, fmt.Errorf("lostfilm verify: read body: %w", err)
	}

	// Signal 2: positive substring. Loose by design.
	if !strings.Contains(string(body), "logout") {
		log.Debug().Str("plugin", pluginName).Str("step", "verify").
			Int("body_len", len(body)).
			Msg("verify failed: no 'logout' substring in /my body")
		return false, nil
	}
	return true, nil
}

// session returns the per-user session, falling back to a no-credentials
// session for the magnet-fallback test fixture path. The transport hook
// is re-applied on every call so test plugins keep the host-rewriter
// active across cookie-jar refreshes.
func (p *plugin) session(creds *domain.TrackerCredential) *forumcommon.Session {
	key := pluginName + ":nocreds"
	if creds != nil {
		key = forumcommon.SessionKey(pluginName, creds.UserID.String())
	}
	sess := p.sessions.GetOrCreate(key, userAgent)
	if p.transport != nil {
		sess.Client.Transport = p.transport
	}
	return sess
}

// fetchURL is a thin GET that reuses the user's session and sets a
// Referer if one is supplied. It is the workhorse used by both the
// series-page parser and the redirector chain.
func (p *plugin) fetchURL(ctx context.Context, target string, sess *forumcommon.Session, referer string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("lostfilm fetchURL build: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	resp, err := sess.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("lostfilm fetchURL: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("lostfilm GET %s -> %d", target, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("lostfilm fetchURL read: %w", err)
	}
	return body, nil
}

// SeasonCatalog implements registry.WithSeasonCatalog. It fetches the
// public /series/<slug>/seasons page and groups the parsed episode
// triples by season. No credentials needed — the catalog is public; only
// the .torrent links are gated.
func (p *plugin) SeasonCatalog(ctx context.Context, rawURL string) ([]registry.Season, error) {
	pageURL, err := p.seasonsURL(rawURL)
	if err != nil {
		return nil, err
	}
	body, err := p.fetch(ctx, pageURL, nil)
	if err != nil {
		return nil, err
	}
	bySeason := map[int][]int{}
	var order []int
	for _, e := range parseEpisodes(body) {
		if _, ok := bySeason[e.Season]; !ok {
			order = append(order, e.Season)
		}
		bySeason[e.Season] = append(bySeason[e.Season], e.Episode)
	}
	sort.Ints(order)
	out := make([]registry.Season, 0, len(order))
	for _, s := range order {
		ep := bySeason[s]
		sort.Ints(ep)
		out = append(out, registry.Season{Number: s, Episodes: ep})
	}
	return out, nil
}

// seasonsURL maps a series landing URL to its full per-season episode
// listing (/series/<slug>/seasons) — the same page SeasonCatalog reads.
// Check uses this (not the landing page) so it sees every released episode,
// including older ones that have scrolled off the landing page's
// recent-episodes widget. A URL without a slug is an error, never fetched as
// it is: a topic stored before the slug pattern was tightened can hold one, and
// fetching it would bypass the active domain and HTTPS.
func (p *plugin) seasonsURL(rawURL string) (string, error) {
	m := urlPattern.FindStringSubmatch(rawURL)
	if m == nil {
		// The URL stays out of the message: it reaches logs, last_error and
		// notifications, and a stored query can hold a private token.
		return "", errors.New("lostfilm: not a series URL; the link must include a series slug")
	}
	return "https://" + p.effectiveDomain() + "/series/" + m[2] + "/seasons", nil
}

// fetch is the simpler GET used by Check to retrieve the series page.
// Like session(), it re-applies the transport hook on every call so the
// test rewriter survives session-jar refreshes.
func (p *plugin) fetch(ctx context.Context, target string, creds *domain.TrackerCredential) ([]byte, error) {
	sess := p.session(creds)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("lostfilm fetch build: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := sess.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("lostfilm fetch: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("lostfilm GET %s -> %d", target, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("lostfilm fetch read: %w", err)
	}
	return body, nil
}
