package notify

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/crypto"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

// ---------------------------------------------------------------------------
// Fake notifier plugins
// ---------------------------------------------------------------------------

// fakeNotifier is a configurable test plugin for the notifier registry.
type fakeNotifier struct {
	name    string
	sendErr error
}

func (f *fakeNotifier) Name() string                           { return f.name }
func (f *fakeNotifier) DisplayName() string                    { return f.name }
func (f *fakeNotifier) ConfigSchema() map[string]any           { return nil }
func (f *fakeNotifier) Test(_ context.Context, _ []byte) error { return nil }
func (f *fakeNotifier) Send(_ context.Context, _ []byte, _ domain.Message) error {
	return f.sendErr
}

// okPlugin always succeeds; failPlugin always returns an error.
// Registered once in init() — RegisterNotifier panics on duplicate names.
var (
	okPlugin   = &fakeNotifier{name: "test-ok-notifier"}
	failPlugin = &fakeNotifier{name: "test-fail-notifier", sendErr: errors.New("send failure")}
)

func init() {
	registry.RegisterNotifier(okPlugin)
	registry.RegisterNotifier(failPlugin)
}

// ---------------------------------------------------------------------------
// Fake repo
// ---------------------------------------------------------------------------

type fakeRepo struct {
	items []*domain.Notifier
	err   error
}

func (f *fakeRepo) ListForUser(_ context.Context, _ uuid.UUID) ([]*domain.Notifier, error) {
	return f.items, f.err
}

// ---------------------------------------------------------------------------
// Helper: build a Dispatcher + pre-encrypted config for tests
// ---------------------------------------------------------------------------

func newTestDispatcher(t *testing.T, repo notifiersRepo) (*Dispatcher, []byte, []byte) {
	t.Helper()
	mk, err := crypto.LoadMasterKey(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatalf("LoadMasterKey: %v", err)
	}
	enc, nonce, err := mk.Encrypt([]byte("{}"))
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	d := New(repo, mk, zerolog.Nop())
	return d, enc, nonce
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestSend_AllSucceed_ReturnsCorrectCount(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)

	repo.items = []*domain.Notifier{
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
	}

	got := d.Send(context.Background(), uid, "updated", domain.Message{Title: "t", Body: "b"})
	if got != 2 {
		t.Errorf("want 2 successes, got %d", got)
	}
}

func TestSend_FiltersByEventSubscription(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)

	repo.items = []*domain.Notifier{
		// Subscribed only to "error" — must NOT receive an "updated" event.
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), Events: []string{"error"}, ConfigEnc: enc, ConfigNonce: nonce},
		// Subscribed to "updated" — must receive it.
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), Events: []string{"updated"}, ConfigEnc: enc, ConfigNonce: nonce},
		// Empty subscription list — defensive default: receives all events.
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
	}

	got := d.Send(context.Background(), uid, "updated", domain.Message{Title: "t"})
	if got != 2 {
		t.Errorf("want 2 (updated-subscribed + catch-all), got %d", got)
	}
}

func TestSend_OneFailOneOk_ReturnsOne(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)

	repo.items = []*domain.Notifier{
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
		{ID: uuid.New(), UserID: uid, NotifierName: failPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
	}

	got := d.Send(context.Background(), uid, "updated", domain.Message{Title: "t", Body: "b"})
	if got != 1 {
		t.Errorf("want 1 success, got %d", got)
	}
}

func TestSend_EmptyList_ReturnsZero(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{items: []*domain.Notifier{}}
	d, _, _ := newTestDispatcher(t, repo)

	got := d.Send(context.Background(), uid, "updated", domain.Message{Title: "t"})
	if got != 0 {
		t.Errorf("want 0, got %d", got)
	}
}

func TestSend_UnknownPlugin_Skipped(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)

	repo.items = []*domain.Notifier{
		{ID: uuid.New(), UserID: uid, NotifierName: "no-such-plugin", ConfigEnc: enc, ConfigNonce: nonce},
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
	}

	got := d.Send(context.Background(), uid, "updated", domain.Message{Title: "t"})
	// unknown plugin is skipped; the ok one still runs
	if got != 1 {
		t.Errorf("want 1, got %d", got)
	}
}

func TestSend_ListError_ReturnsZero(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{err: errors.New("db error")}
	d, _, _ := newTestDispatcher(t, repo)

	got := d.Send(context.Background(), uid, "updated", domain.Message{Title: "t"})
	if got != 0 {
		t.Errorf("want 0 on list error, got %d", got)
	}
}

func TestSend_DecryptError_Skipped(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)

	repo.items = []*domain.Notifier{
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: []byte("not-encrypted"), ConfigNonce: []byte("bad")},
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
	}

	got := d.Send(context.Background(), uid, "updated", domain.Message{Title: "t"})
	// decrypt failure is skipped; the sibling ok notifier still fires
	if got != 1 {
		t.Errorf("want 1, got %d", got)
	}
}

func TestSendVia_NilID_NoDefaults_ReturnsZero(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)

	// Neither notifier is marked IsDefault — strict silence expected.
	repo.items = []*domain.Notifier{
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
	}

	got := d.SendVia(context.Background(), uid, nil, "updated", domain.Message{Title: "t"})
	if got != 0 {
		t.Errorf("want 0 (no defaults, strict silence), got %d", got)
	}
}

func TestSendVia_TargetsSingleNotifier(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)

	target := uuid.New()
	repo.items = []*domain.Notifier{
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
		{ID: target, UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
	}

	got := d.SendVia(context.Background(), uid, &target, "updated", domain.Message{Title: "t"})
	if got != 1 {
		t.Errorf("want 1 (only the targeted notifier), got %d", got)
	}
}

func TestSendVia_TargetUnsubscribedToEvent_ReturnsZero(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)

	target := uuid.New()
	repo.items = []*domain.Notifier{
		// Targeted notifier is subscribed only to "error" — an "updated"
		// event must NOT reach it even though it was explicitly selected.
		{ID: target, UserID: uid, NotifierName: okPlugin.Name(), Events: []string{"error"}, ConfigEnc: enc, ConfigNonce: nonce},
	}

	got := d.SendVia(context.Background(), uid, &target, "updated", domain.Message{Title: "t"})
	if got != 0 {
		t.Errorf("want 0 (target not subscribed to updated), got %d", got)
	}
}

func TestSendVia_UnknownTarget_ReturnsZero(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)

	repo.items = []*domain.Notifier{
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
	}

	missing := uuid.New()
	got := d.SendVia(context.Background(), uid, &missing, "updated", domain.Message{Title: "t"})
	if got != 0 {
		t.Errorf("want 0 (target id not in user's list), got %d", got)
	}
}

// TestSendVia_TargetFound_SendFails_ReturnsZero: the targeted notifier is
// found and subscribed to the event, but the plugin's Send call errors.
// The matched-but-failed-send branch in SendVia must return 0.
func TestSendVia_TargetFound_SendFails_ReturnsZero(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)

	target := uuid.New()
	repo.items = []*domain.Notifier{
		// The target notifier is subscribed to all events (empty Events list)
		// and uses failPlugin, so sendOne will find it, pass subscription
		// filtering, decrypt OK, but return false when Send errors.
		{ID: target, UserID: uid, NotifierName: failPlugin.Name(), ConfigEnc: enc, ConfigNonce: nonce},
	}

	got := d.SendVia(context.Background(), uid, &target, "updated", domain.Message{Title: "t"})
	if got != 0 {
		t.Errorf("want 0 (target found but send failed), got %d", got)
	}
}

func TestSendVia_NilID_SendsToDefaultsOnly(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)
	repo.items = []*domain.Notifier{
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), IsDefault: true, ConfigEnc: enc, ConfigNonce: nonce},
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), IsDefault: false, ConfigEnc: enc, ConfigNonce: nonce},
	}
	got := d.SendVia(context.Background(), uid, nil, "updated", domain.Message{Title: "t"})
	if got != 1 {
		t.Errorf("want 1 (only the default notifier), got %d", got)
	}
}

func TestSendVia_NilID_NoDefaults_SendsNothing(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)
	repo.items = []*domain.Notifier{
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), IsDefault: false, ConfigEnc: enc, ConfigNonce: nonce},
	}
	got := d.SendVia(context.Background(), uid, nil, "updated", domain.Message{Title: "t"})
	if got != 0 {
		t.Errorf("want 0 (no defaults set = strict silence), got %d", got)
	}
}

func TestSendVia_NilID_DefaultRespectsSubscription(t *testing.T) {
	uid := uuid.New()
	repo := &fakeRepo{}
	d, enc, nonce := newTestDispatcher(t, repo)
	repo.items = []*domain.Notifier{
		{ID: uuid.New(), UserID: uid, NotifierName: okPlugin.Name(), IsDefault: true, Events: []string{"error"}, ConfigEnc: enc, ConfigNonce: nonce},
	}
	got := d.SendVia(context.Background(), uid, nil, "updated", domain.Message{Title: "t"})
	if got != 0 {
		t.Errorf("want 0 (default not subscribed to updated), got %d", got)
	}
}

func TestSubscribed_LegacyUpdated_MatchesNewReleaseEvents(t *testing.T) {
	legacy := []string{"updated", "error"}
	for _, ev := range []string{"release.found", "download.submitted", "download.completed"} {
		if !subscribed(legacy, ev) {
			t.Errorf("legacy 'updated' should match %s", ev)
		}
	}
}

func TestSubscribed_LegacyError_MatchesErrorEvents(t *testing.T) {
	legacy := []string{"error"}
	for _, ev := range []string{"check.failed", "session.expired", "series.missing", "series.returned", "topic.removed", "topic.paused", "cleanup.held"} {
		if !subscribed(legacy, ev) {
			t.Errorf("legacy 'error' should match %s", ev)
		}
	}
	if subscribed(legacy, "release.found") {
		t.Error("legacy 'error' must NOT match release.found")
	}
}

func TestSubscribed_Canonical_DirectMatch(t *testing.T) {
	if !subscribed([]string{"download.completed"}, "download.completed") {
		t.Error("canonical event should match itself")
	}
	if subscribed([]string{"download.completed"}, "release.found") {
		t.Error("canonical subscription must not match a different event")
	}
}

func TestSubscribed_EmptyMeansAll(t *testing.T) {
	if !subscribed(nil, "anything") {
		t.Error("empty subscription should match all")
	}
}
