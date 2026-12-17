package registry

import (
	"strings"
	"testing"
)

// sourceURLTracker claims one host; only the one with domains is public.
type sourceURLTracker struct {
	Tracker
	name, host string
}

func (t sourceURLTracker) Name() string             { return t.name }
func (t sourceURLTracker) CanParse(raw string) bool { return strings.Contains(raw, t.host) }

type sourceURLSiteTracker struct{ sourceURLTracker }

func (t sourceURLSiteTracker) Domains() []string { return []string{t.host} }

func TestPublicSourceURL(t *testing.T) {
	Reset()
	defer Reset()
	RegisterTracker(sourceURLSiteTracker{sourceURLTracker{name: "test-source-site", host: "site.source.test"}})
	RegisterTracker(sourceURLTracker{name: "test-source-indexer", host: "indexer.source.test"})
	for raw, want := range map[string]string{
		"https://site.source.test/forum/viewtopic.php?t=1":                                    "https://site.source.test/forum/viewtopic.php?t=1",
		"https://site.source.test/details.php?id=2":                                           "https://site.source.test/details.php?id=2",
		"https://site.source.test/series/TEST/":                                               "https://site.source.test/series/TEST/",
		"https://user:TEST-SECRET@site.source.test/x.php?t=1&sid=TEST-SECRET#key=TEST-SECRET": "https://site.source.test/x.php?t=1",
		"torznab+https://indexer.source.test/api?apikey=TEST-SECRET&q=TEST":                   "",
		"https://indexer.source.test/TEST-SECRET/a.torrent":                                   "",
		"magnet:?xt=urn:btih:TEST&tr=https://site.source.test/TEST-SECRET/announce":           "",
		"https://unknown.source.test/x":                                                       "",
		"":                                                                                    "",
	} {
		if got := PublicSourceURL(raw); got != want {
			t.Errorf("PublicSourceURL(%q) = %q, want %q", raw, got, want)
		}
	}
}
