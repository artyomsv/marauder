package anilibria

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

// codecTestTorrents returns an AVC and an HEVC variant of one release. The
// HEVC one is newer, as on the live "Fool Night" release on 2026-11-28,
// where it was updated 34 seconds after the AVC one.
func codecTestTorrents() (avc, hevc aniLibertyTorrent) {
	avc = validAniLibertyTestTorrent()
	avc.Codec = aniLibertyCodec{Value: "x264/AVC", Label: "AVC"}
	hevc = validAniLibertyTestTorrent()
	hevc.Hash = "89abcdef0123456789abcdef0123456789abcdef"
	hevc.Label = "Example - AniLiberty.TOP [WEB-DL 1080p][HEVC][1-2]"
	hevc.Magnet = "magnet:?xt=urn:btih:" + hevc.Hash
	hevc.UpdatedAt = avc.UpdatedAt.Add(34 * time.Second)
	hevc.Codec = aniLibertyCodec{Value: "x265/HEVC", Label: "HEVC"}
	return avc, hevc
}

func TestSelectAniLibertyTorrent_Codec_SelectsChosenVariant(t *testing.T) {
	avc, hevc := codecTestTorrents()
	tests := []struct {
		name  string
		codec string
		want  string
	}{
		{"no codec keeps the newest", "", hevc.Hash},
		{"AVC wins over a newer HEVC", "AVC", avc.Hash},
		{"HEVC", "HEVC", hevc.Hash},
		{"match ignores case", "hevc", hevc.Hash},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := selectAniLibertyTorrent([]aniLibertyTorrent{avc, hevc}, "", "", tt.codec)
			if err != nil {
				t.Fatalf("selectAniLibertyTorrent: %v", err)
			}
			if got.Hash != tt.want {
				t.Errorf("hash = %q, want %q", got.Hash, tt.want)
			}
		})
	}
}

func TestSelectAniLibertyTorrent_CodecMissing_FailsClosed(t *testing.T) {
	avc, _ := codecTestTorrents()
	_, err := selectAniLibertyTorrent([]aniLibertyTorrent{avc}, "", "", "HEVC")
	if err == nil || !strings.Contains(err.Error(), "no HEVC torrent") {
		t.Fatalf("error = %v, want a missing-codec error", err)
	}
}

func TestSelectAniLibertyTorrent_SonarrVariant_WinsOverCodec(t *testing.T) {
	avc, hevc := codecTestTorrents()
	got, err := selectAniLibertyTorrent([]aniLibertyTorrent{avc, hevc}, hevc.Hash, "", "AVC")
	if err != nil {
		t.Fatalf("selectAniLibertyTorrent: %v", err)
	}
	if got.Hash != hevc.Hash {
		t.Errorf("hash = %q, want the Sonarr-grabbed HEVC %q", got.Hash, hevc.Hash)
	}
}

func TestTorrentHasCodec(t *testing.T) {
	avc, hevc := codecTestTorrents()
	noCodec := hevc
	noCodec.Codec = aniLibertyCodec{}
	valueOnly := hevc
	valueOnly.Codec = aniLibertyCodec{Value: "x265/HEVC"}
	tests := []struct {
		name    string
		torrent aniLibertyTorrent
		codec   string
		want    bool
	}{
		{"label matches", avc, "AVC", true},
		{"other codec", avc, "HEVC", false},
		{"value part matches", valueOnly, "HEVC", true},
		{"no codec object falls back to the label tag", noCodec, "HEVC", true},
		{"label fallback rejects the other codec", noCodec, "AVC", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := torrentHasCodec(tt.torrent, tt.codec); got != tt.want {
				t.Errorf("torrentHasCodec(%q) = %v, want %v", tt.codec, got, tt.want)
			}
		})
	}
}

func TestQualities_OffersCodecs(t *testing.T) {
	p := &plugin{}
	if got, want := p.Qualities(), []string{"AVC", "HEVC"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Qualities() = %v, want %v", got, want)
	}
	if got := p.DefaultQuality(); got != "AVC" {
		t.Errorf("DefaultQuality() = %q, want AVC", got)
	}
}

// newCodecFixturePlugin serves a release whose torrent labels carry no
// codec tag, so only the decoded "codec" object can tell the variants
// apart. HEVC is the newer one.
func newCodecFixturePlugin(t *testing.T) *plugin {
	t.Helper()
	release := `{"id":10359,"alias":"fool-night","name":{"main":"Fool Night"}}`
	torrent := func(hash, codec, updated string) string {
		return `{"hash":"` + hash + `","label":"Fool Night - AniLiberty.TOP [WEB-DL 1080p][1]",` +
			`"magnet":"magnet:?xt=urn:btih:` + hash + `","updated_at":"` + updated + `",` +
			`"codec":` + codec + `,"release":` + release + `}`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/app/search/releases":
			_, _ = w.Write([]byte(`[` + release + `]`))
		case "/api/v1/anime/torrents/release/10359":
			_, _ = w.Write([]byte(`[` +
				torrent(aniLibertyAVCHash, `{"value":"x264/AVC","label":"AVC"}`, "2026-11-27T21:20:56Z") + `,` +
				torrent(aniLibertyHEVCHash, `{"value":"x265/HEVC","label":"HEVC"}`, "2026-11-27T21:21:30Z") +
				`]`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return &plugin{
		httpClient:        &http.Client{Timeout: 5 * time.Second},
		aniLibertyAPIBase: srv.URL + "/api/v1",
	}
}

// TestCheck_TopicQuality_SelectsCodec runs the stored "quality" through
// Check and the API's JSON codec object.
func TestCheck_TopicQuality_SelectsCodec(t *testing.T) {
	tests := []struct {
		quality string
		want    string
	}{
		{"AVC", aniLibertyAVCHash},
		{"HEVC", aniLibertyHEVCHash},
	}
	for _, tt := range tests {
		t.Run(tt.quality, func(t *testing.T) {
			p := newCodecFixturePlugin(t)
			topic, err := p.Parse(context.Background(), "https://aniliberty.top/anime/releases/release/fool-night/")
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			topic.Extra["quality"] = tt.quality
			check, err := p.Check(context.Background(), topic, nil)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if check.Hash != tt.want {
				t.Errorf("Check Hash = %q, want %q", check.Hash, tt.want)
			}
		})
	}
}

// TestParse_NewTopic_DefaultsToAVC: a topic created without a choice gets
// AVC, even though HEVC is newer.
func TestParse_NewTopic_DefaultsToAVC(t *testing.T) {
	p := newCodecFixturePlugin(t)
	topic, err := p.Parse(context.Background(), "https://aniliberty.top/anime/releases/release/fool-night/")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	check, err := p.Check(context.Background(), topic, nil)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if check.Hash != aniLibertyAVCHash {
		t.Errorf("Check Hash = %q, want AVC %q", check.Hash, aniLibertyAVCHash)
	}
}

// TestCheck_LegacySlugOnlyTopic_UsesAniLibertyAPI covers a topic stored
// before issue #262: its extra holds only "slug", and the v3 API it used to
// read answers 410 Gone.
func TestCheck_LegacySlugOnlyTopic_UsesAniLibertyAPI(t *testing.T) {
	p := newAniLibertyTestPlugin(t, false)
	topic := &domain.Topic{
		TrackerName: pluginName,
		URL:         "https://anilibria.tv/release/grand-blue-season-3.html",
		Extra:       map[string]any{"slug": "grand-blue-season-3"},
	}
	check, err := p.Check(context.Background(), topic, nil)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if check.Hash != aniLibertyAVCHash {
		t.Errorf("Check Hash = %q, want %q", check.Hash, aniLibertyAVCHash)
	}
	payload, err := p.Download(context.Background(), topic, check, nil)
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	if !strings.Contains(payload.MagnetURI, aniLibertyAVCHash) {
		t.Errorf("MagnetURI = %q, want the AVC magnet", payload.MagnetURI)
	}
}
