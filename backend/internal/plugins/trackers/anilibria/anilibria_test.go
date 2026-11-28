package anilibria

import (
	"context"
	"reflect"
	"testing"

	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

func TestCanParse_KnownURLs_MatchExpected(t *testing.T) {
	p := &plugin{}
	cases := map[string]bool{
		"https://anilibria.tv/release/example-slug.html":     true,
		"https://www.anilibria.tv/release/example-slug.html": true,
		"https://anilibria.tv/catalog":                       false,
		"":                                                   false,
	}
	for u, want := range cases {
		if got := p.CanParse(u); got != want {
			t.Errorf("CanParse(%q) = %v, want %v", u, got, want)
		}
	}
}

func TestCanParse_CustomDomain_AllowedViaResolver(t *testing.T) {
	registry.SetDomainResolver(func(name string) registry.DomainConfig {
		if name == "anilibria" {
			return registry.DomainConfig{Custom: []string{"anilibria.example"}}
		}
		return registry.DomainConfig{}
	})
	t.Cleanup(func() { registry.SetDomainResolver(nil) })
	p := &plugin{}
	if !p.CanParse("https://anilibria.example/release/example-slug.html") {
		t.Error("custom domain should parse")
	}
	if p.CanParse("https://evil.example/release/example-slug.html") {
		t.Error("unlisted domain must not parse")
	}
}

// TestParse_LegacyURL_StoresAniLibertyAlias: a legacy URL becomes an
// AniLiberty topic, because the slug is the release alias there.
func TestParse_LegacyURL_StoresAniLibertyAlias(t *testing.T) {
	p := &plugin{}
	topic, err := p.Parse(context.Background(), "https://anilibria.tv/release/example-slug.html")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"provider": aniLibertyProvider, "alias": "example-slug", "slug": "example-slug"}
	if !reflect.DeepEqual(topic.Extra, want) {
		t.Errorf("Extra = %v, want %v", topic.Extra, want)
	}
}

func TestDomains_CanonicalFirst(t *testing.T) {
	p := &plugin{}
	want := []string{"anilibria.tv"}
	if !reflect.DeepEqual(p.Domains(), want) {
		t.Errorf("Domains() = %v, want %v", p.Domains(), want)
	}
}

// TestCheck_ActiveMirror_DoesNotMoveAPIHost is issue #262: with
// aniliberty.top set as the active domain, the old code built
// api.aniliberty.top/v3, a host that does not exist.
func TestCheck_ActiveMirror_DoesNotMoveAPIHost(t *testing.T) {
	registry.SetDomainResolver(func(string) registry.DomainConfig {
		return registry.DomainConfig{Active: "aniliberty.top", Custom: []string{"aniliberty.top"}}
	})
	t.Cleanup(func() { registry.SetDomainResolver(nil) })
	p := newAniLibertyTestPlugin(t, false)
	topic, err := p.Parse(context.Background(), "https://anilibria.tv/release/grand-blue-season-3.html")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if _, err := p.Check(context.Background(), topic, nil); err != nil {
		t.Fatalf("Check: %v", err)
	}
}
