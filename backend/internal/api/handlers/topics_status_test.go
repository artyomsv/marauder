package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

// --- fakes for the status endpoint -------------------------------------

type fakeDeliveriesStore struct {
	items   []*domain.TopicDelivery
	listErr error

	deleted    bool
	deletedFor [2]uuid.UUID // the (topic, user) pair DeleteForTopic was scoped to
	deleteErr  error
}

func (f *fakeDeliveriesStore) ListForTopic(context.Context, uuid.UUID) ([]*domain.TopicDelivery, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.items, nil
}

// DeleteForTopic honours context cancellation the way pgx does, so a test can
// prove the handler detached from the request context before calling it.
func (f *fakeDeliveriesStore) DeleteForTopic(ctx context.Context, topicID, userID uuid.UUID) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	f.deleted = true
	f.deletedFor = [2]uuid.UUID{topicID, userID}
	return int64(len(f.items)), f.deleteErr
}

type fakeClientsLookup struct{ client *domain.Client }

func (f *fakeClientsLookup) GetByID(context.Context, uuid.UUID, uuid.UUID) (*domain.Client, error) {
	return f.client, nil
}
func (f *fakeClientsLookup) GetDefault(context.Context, uuid.UUID) (*domain.Client, error) {
	return f.client, nil
}

type passthroughDecryptor struct{}

func (passthroughDecryptor) Decrypt(ct, _ []byte) ([]byte, error) { return ct, nil }

// statusClientSingleton is registered once (registry is global) and its
// canned statuses are set per-test before the call.
type fakeStatusClient struct {
	name     string
	statuses []registry.TorrentStatus
}

func (f *fakeStatusClient) Name() string                 { return f.name }
func (f *fakeStatusClient) DisplayName() string          { return f.name }
func (f *fakeStatusClient) ConfigSchema() map[string]any { return nil }
func (f *fakeStatusClient) Test(context.Context, []byte) error {
	return nil
}
func (f *fakeStatusClient) Add(context.Context, []byte, *domain.Payload, domain.AddOptions) error {
	return nil
}
func (f *fakeStatusClient) Status(_ context.Context, _ []byte, _ []string) ([]registry.TorrentStatus, error) {
	return f.statuses, nil
}

const fakeStatusClientName = "fakestatusclient"

var statusClientSingleton = &fakeStatusClient{name: fakeStatusClientName}

func init() {
	registry.RegisterClient(statusClientSingleton)
}

// statusResp mirrors the JSON the Status handler emits.
type statusResp struct {
	ClientSupportsStatus bool `json:"client_supports_status"`
	Deliveries           []struct {
		Label       string    `json:"label"`
		Infohash    string    `json:"infohash"`
		DeliveredAt time.Time `json:"delivered_at"`
		State       string    `json:"state"`
		PercentDone *float64  `json:"percent_done"`
		Unfinished  bool      `json:"unfinished"`
		Episodes    []int     `json:"episodes"`
	} `json:"deliveries"`
}

func TestTopicsStatus_LiveAugmentsDeliveries(t *testing.T) {
	topicID := uuid.New()
	clientID := uuid.New()
	store := &fakeTopicStore{getByID: &domain.Topic{
		ID: topicID, ClientID: &clientID, TrackerName: "x", DisplayName: "Show",
	}}
	deliveries := &fakeDeliveriesStore{items: []*domain.TopicDelivery{
		{Infohash: "aaa", Label: "s01e01", DeliveredAt: time.Now()},
		{Infohash: "bbb", Label: "s01e02", DeliveredAt: time.Now()},
	}}
	// Live status for "aaa" only (uppercase to prove the handler lower-cases
	// before matching); "bbb" is unknown to the client → stays "delivered".
	statusClientSingleton.statuses = []registry.TorrentStatus{
		{Hash: "AAA", PercentDone: 0.5, State: registry.StateDownloading},
	}
	t.Cleanup(func() { statusClientSingleton.statuses = nil })

	h := &Topics{
		Topics:     store,
		Deliveries: deliveries,
		Clients:    &fakeClientsLookup{client: &domain.Client{ID: clientID, ClientName: fakeStatusClientName}},
		Master:     passthroughDecryptor{},
		BaseURL:    "http://test",
	}

	w := httptest.NewRecorder()
	req := withURLParam(authedReq(t, uuid.New(), nil), "id", topicID.String())
	h.Status(w, req)

	if w.Code != 200 {
		t.Fatalf("status %d, want 200; body %s", w.Code, w.Body.String())
	}
	var resp statusResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.ClientSupportsStatus {
		t.Error("expected client_supports_status=true")
	}
	if len(resp.Deliveries) != 2 {
		t.Fatalf("got %d deliveries, want 2", len(resp.Deliveries))
	}
	a := resp.Deliveries[0]
	if a.Infohash != "aaa" || a.State != registry.StateDownloading || a.PercentDone == nil || *a.PercentDone != 0.5 {
		t.Errorf("aaa item = %+v, want downloading @ 0.5", a)
	}
	b := resp.Deliveries[1]
	if b.Infohash != "bbb" || b.State != "delivered" || b.PercentDone != nil {
		t.Errorf("bbb item = %+v, want state=delivered, percent=nil", b)
	}
}

func TestTopicsStatus_NoCapability_DeliveredOnly(t *testing.T) {
	topicID := uuid.New()
	store := &fakeTopicStore{getByID: &domain.Topic{ID: topicID, DisplayName: "Show"}}
	deliveries := &fakeDeliveriesStore{items: []*domain.TopicDelivery{
		{Infohash: "ccc", Label: "Some.Release.1080p", DeliveredAt: time.Now()},
	}}
	// No client wired (and no default) → liveStatus returns false/empty.
	h := &Topics{
		Topics:     store,
		Deliveries: deliveries,
		Clients:    &fakeClientsLookup{client: nil},
		Master:     passthroughDecryptor{},
		BaseURL:    "http://test",
	}

	w := httptest.NewRecorder()
	req := withURLParam(authedReq(t, uuid.New(), nil), "id", topicID.String())
	h.Status(w, req)

	if w.Code != 200 {
		t.Fatalf("status %d, want 200; body %s", w.Code, w.Body.String())
	}
	var resp statusResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.ClientSupportsStatus {
		t.Error("expected client_supports_status=false")
	}
	if len(resp.Deliveries) != 1 || resp.Deliveries[0].State != "delivered" {
		t.Errorf("deliveries = %+v, want one delivered item", resp.Deliveries)
	}
}

func TestTopicsStatus_SeasonPackListsItsEpisodes(t *testing.T) {
	files := func(paths ...string) []domain.TorrentFile {
		out := make([]domain.TorrentFile, 0, len(paths))
		for _, p := range paths {
			size := int64(100)
			switch {
			case strings.Contains(p, "EMPTY"):
				size = 0
			case strings.Contains(p, "-sample"):
				size = 1
			}
			out = append(out, domain.TorrentFile{Path: p, Size: size})
		}
		return out
	}
	tests := []struct {
		name  string
		label string
		files []domain.TorrentFile
		want  []int
	}{
		{"pack out of order, with an extra", "s01e01", files("TEST.S01E03.mkv", "TEST.S01E01.mkv", "TEST.S01E02.mkv", "readme.txt"), []int{1, 2, 3}},
		{"pack with a gap", "s02e01", files("TEST.S02E01.mkv", "TEST.S02E03.mkv"), []int{1, 3}},
		{"one episode with subtitles", "s01e04", files("TEST.S01E04.mkv", "TEST.S01E04.srt"), nil},
		{"one file", "s01e05", files("TEST.S01E05.mkv"), nil},
		{"one file with several episodes", "s01e01", files("TEST.S01E01-E03.mkv"), []int{1, 2, 3}},
		{"the same episodes twice", "s01e01", files("a/TEST.S01E01-E02.mkv", "b/TEST.S01E01-E02.mkv"), []int{1, 2}},
		{"empty video", "s01e01", files("TEST.S01E01.mkv", "TEST.S01E02.EMPTY.mkv"), nil},
		{"sample", "s01e01", files("TEST.S01E01.mkv", "Samples/TEST.S01E02-sample.mkv"), nil},
		{"series called sample", "s01e01", files("The.Sample.S01E01.mkv", "The.Sample.S01E02.mkv"), []int{1, 2}},
		{"episode called sample", "s01e01", files("TEST.S01E01.mkv", "TEST.S01E02.Free.Sample.mkv"), []int{1, 2}},
		{"unknown files", "s01e06", nil, nil},
		{"file names without episodes", "s01e07", files("TEST a.mkv", "TEST b.mkv"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			topicID := uuid.New()
			h := &Topics{
				Topics: &fakeTopicStore{getByID: &domain.Topic{ID: topicID, DisplayName: "TEST Show"}},
				Deliveries: &fakeDeliveriesStore{items: []*domain.TopicDelivery{
					{Infohash: "aaa", Label: tt.label, DeliveredAt: time.Now(), Files: tt.files},
				}},
				Clients: &fakeClientsLookup{},
				Master:  passthroughDecryptor{},
				BaseURL: "http://test",
			}
			w := httptest.NewRecorder()
			h.Status(w, withURLParam(authedReq(t, uuid.New(), nil), "id", topicID.String()))
			var resp statusResp
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("decode: %v; body %s", err, w.Body.String())
			}
			if len(resp.Deliveries) != 1 || !slices.Equal(resp.Deliveries[0].Episodes, tt.want) {
				t.Errorf("deliveries = %+v, want episodes %v", resp.Deliveries, tt.want)
			}
			// Absent, not null, when the label says it all.
			if got := strings.Contains(w.Body.String(), `"episodes"`); got != (tt.want != nil) {
				t.Errorf("episodes key present = %v, body %s", got, w.Body.String())
			}
		})
	}
}

type clientsByID map[uuid.UUID]string // id → plugin name

func (c clientsByID) GetByID(_ context.Context, id, _ uuid.UUID) (*domain.Client, error) {
	name, ok := c[id]
	if !ok {
		return nil, repo.ErrNotFound
	}
	if name == "" {
		return nil, errors.New("TEST database error")
	}
	return &domain.Client{ID: id, ClientName: name}, nil
}

func (c clientsByID) GetDefault(context.Context, uuid.UUID) (*domain.Client, error) {
	return nil, repo.ErrNotFound
}

// Whether a missing live figure means "not finished" depends on the client the
// delivery went to, not on the topic's present one.
func TestTopicsStatus_Unfinished(t *testing.T) {
	withStatus, without, broken, gone := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	clients := clientsByID{withStatus: fakeStatusClientName, without: "TEST-no-status", broken: ""}
	tests := []struct {
		name       string
		topic      uuid.UUID // the topic's present client
		delivered  *uuid.UUID
		completed  bool
		watcherOff bool
		want       bool
	}{
		{name: "client does not know it", topic: withStatus, delivered: &withStatus, want: true},
		{name: "seen to finish", topic: withStatus, delivered: &withStatus, completed: true},
		{name: "topic moved to a client without status", topic: without, delivered: &withStatus, want: true},
		{name: "topic moved from a client without status", topic: withStatus, delivered: &without},
		{name: "watcher off", topic: withStatus, delivered: &withStatus, watcherOff: true},
		{name: "client deleted", topic: withStatus, delivered: &gone},
		{name: "no client recorded", topic: withStatus},
		{name: "client not readable", topic: withStatus, delivered: &broken, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			topicID := uuid.New()
			h := &Topics{
				Topics: &fakeTopicStore{getByID: &domain.Topic{ID: topicID, ClientID: &tt.topic, DisplayName: "TEST Show"}},
				Deliveries: &fakeDeliveriesStore{items: []*domain.TopicDelivery{
					{Infohash: "aaa", Label: "s01e01", DeliveredAt: time.Now(), ClientID: tt.delivered, Completed: tt.completed},
				}},
				Clients:             clients,
				Master:              passthroughDecryptor{},
				BaseURL:             "http://test",
				CompletionsRecorded: !tt.watcherOff,
			}
			w := httptest.NewRecorder()
			h.Status(w, withURLParam(authedReq(t, uuid.New(), nil), "id", topicID.String()))
			var resp statusResp
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("decode: %v; body %s", err, w.Body.String())
			}
			if len(resp.Deliveries) != 1 || resp.Deliveries[0].Unfinished != tt.want {
				t.Errorf("deliveries = %+v, want unfinished %v", resp.Deliveries, tt.want)
			}
		})
	}
}
