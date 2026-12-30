package lostfilm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/extra"
	"github.com/artyomsv/marauder/backend/internal/plugins/e2etest"
	"github.com/artyomsv/marauder/backend/internal/plugins/trackers/forumcommon"
)

func TestSeasonCatalog_GroupsBySeason(t *testing.T) {
	html := `<div data-code="442-1-1"></div><div data-code="442-1-2"></div>` +
		`<div data-code="442-2-1"></div><div data-code="442-2-2"></div><div data-code="442-2-3"></div>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/seasons") {
			_, _ = w.Write([]byte(html))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	host := strings.TrimPrefix(srv.URL, "http://")
	p := &plugin{
		sessions:          forumcommon.New(),
		domain:            "www.lostfilm.tv",
		transport:         &e2etest.HostRewriteTransport{From: "www.lostfilm.tv", To: host, Inner: &allHostsToTest{To: host}},
		redirectValidator: permissiveRedirectValidator,
	}
	seasons, err := p.SeasonCatalog(context.Background(), "https://www.lostfilm.tv/series/The_Boys")
	if err != nil {
		t.Fatalf("SeasonCatalog: %v", err)
	}
	if len(seasons) != 2 {
		t.Fatalf("seasons = %d, want 2", len(seasons))
	}
	if seasons[0].Number != 1 || len(seasons[0].Episodes) != 2 {
		t.Errorf("season1 = %+v, want {1,[1 2]}", seasons[0])
	}
	if seasons[1].Number != 2 || len(seasons[1].Episodes) != 3 {
		t.Errorf("season2 = %+v, want {2,[1 2 3]}", seasons[1])
	}
}

func TestSeasonCatalog_RejectsNonSeriesURL(t *testing.T) {
	p := &plugin{sessions: forumcommon.New(), domain: "www.lostfilm.tv"}
	if _, err := p.SeasonCatalog(context.Background(), "https://example.com/x"); err == nil {
		t.Error("want error for non-series URL")
	}
}

// newSampleSeriesPlugin serves a fictional series the way LostFilm does: the
// full catalog only at the exact /seasons path, and the landing page, with the
// newest episode alone, at the series path. The site ignores the query, so a
// "/seasons" that ends up inside it gets the landing page.
func newSampleSeriesPlugin(t *testing.T) *plugin {
	t.Helper()
	const (
		head    = `<title>Sample Series - LostFilm.TV</title><meta property="og:image" content="https://static.example.com/poster.jpg">`
		landing = head + `<div data-code="999-2-2"></div>`
		seasons = head + `<div data-code="999-1-1"></div><div data-code="999-2-1"></div><div data-code="999-2-2"></div>`
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/series/sample-series/seasons":
			_, _ = w.Write([]byte(seasons))
		case "/series/sample-series", "/series/sample-series/":
			_, _ = w.Write([]byte(landing))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	host := strings.TrimPrefix(srv.URL, "http://")
	return &plugin{
		sessions:          forumcommon.New(),
		domain:            "www.lostfilm.tv",
		transport:         &e2etest.HostRewriteTransport{From: "www.lostfilm.tv", To: host, Inner: &allHostsToTest{To: host}},
		redirectValidator: permissiveRedirectValidator,
	}
}

func TestSeriesURL_IgnoresQueryAndFragment(t *testing.T) {
	for _, raw := range []string{
		"https://lostfilm.tv/series/sample-series",
		"https://lostfilm.tv/series/sample-series?ref=sq",
		"https://lostfilm.tv/series/sample-series/?ref=sq",
		"https://lostfilm.tv/series/sample-series#top",
		"https://lostfilm.tv/series/sample-series/seasons?ref=sq",
	} {
		t.Run(raw, func(t *testing.T) {
			p := newSampleSeriesPlugin(t)
			ctx := context.Background()

			topic, err := p.Parse(ctx, raw)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if got := extra.String(topic.Extra, "slug", ""); got != "sample-series" {
				t.Errorf("slug = %q, want sample-series", got)
			}

			catalog, err := p.SeasonCatalog(ctx, raw)
			if err != nil {
				t.Fatalf("SeasonCatalog: %v", err)
			}
			if len(catalog) != 2 {
				t.Errorf("catalog = %+v, want seasons 1 and 2", catalog)
			}

			check, err := p.Check(ctx, topic, nil)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			pending := extra.StringSlice(check.Extra, "pending_episodes")
			if got, want := strings.Join(pending, ","), "999001001,999002001,999002002"; got != want {
				t.Errorf("pending = %q, want %q", got, want)
			}

			meta, err := p.ResolveMetadata(ctx, raw, nil)
			if err != nil {
				t.Fatalf("ResolveMetadata: %v", err)
			}
			if meta.Title != "Sample Series" || meta.ImageURL != "https://static.example.com/poster.jpg" {
				t.Errorf("metadata = %+v, want the title and poster of the series page", meta)
			}
		})
	}
}

// A topic stored before the slug pattern was tightened can hold a URL without
// a slug. Check must refuse it rather than request the stored host as it is.
func TestCheck_URLWithoutSlug_ErrorsWithoutRequest(t *testing.T) {
	requests := 0
	p := &plugin{
		sessions: forumcommon.New(),
		domain:   "www.lostfilm.tv",
		transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			requests++
			return nil, http.ErrServerClosed
		}),
	}
	topic := &domain.Topic{URL: "http://lostfilm.tv/series/?ref=sq", Extra: map[string]any{}}
	_, err := p.Check(context.Background(), topic, nil)
	if err == nil || !strings.Contains(err.Error(), "not a series URL") {
		t.Errorf("err = %v, want a not-a-series-URL error", err)
	}
	if err != nil && strings.Contains(err.Error(), "ref=sq") {
		t.Errorf("err = %v, must not contain the stored URL", err)
	}
	if requests != 0 {
		t.Errorf("requests = %d, want 0", requests)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
