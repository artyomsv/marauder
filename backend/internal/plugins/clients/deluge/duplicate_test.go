package deluge

import (
	"context"
	"testing"

	"github.com/artyomsv/marauder/backend/internal/domain"
)

func TestAdd_TorrentAlreadyInDeluge(t *testing.T) {
	const hash = "0000000000000000000000000000000000000001"
	payloads := map[string]*domain.Payload{
		"magnet": {MagnetURI: "magnet:?xt=urn:btih:" + hash},
		"file":   {TorrentFile: []byte("d4:infode"), FileName: "TEST.torrent"},
	}
	answers := map[string]struct {
		rpcErr  string
		wantErr bool
	}{
		"already there": {"Torrent already in session (" + hash + ").", false},
		"refused":       {"Unable to add torrent, decoding filedump failed", true},
	}
	for kind, payload := range payloads {
		for name, tc := range answers {
			t.Run(kind+" "+name, func(t *testing.T) {
				srv := removeServerWithError(t, tc.rpcErr)
				p := &plugin{sessions: map[string]*session{}}
				err := p.Add(context.Background(), delugeCfg(srv.URL), payload, domain.AddOptions{})
				if (err != nil) != tc.wantErr {
					t.Errorf("err = %v, want an error: %v", err, tc.wantErr)
				}
			})
		}
	}
}
