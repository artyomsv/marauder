package events

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

type fakeRecorder struct {
	got    *domain.TopicEvent
	retID  int64
	called int
}

func (f *fakeRecorder) Record(_ context.Context, e *domain.TopicEvent) (int64, error) {
	f.called++
	f.got = e
	return f.retID, nil
}

type fakeNotifier struct {
	event      string
	notifierID *uuid.UUID
	msg        domain.Message
	called     int
}

func (f *fakeNotifier) SendVia(_ context.Context, _ uuid.UUID, nid *uuid.UUID, event string, msg domain.Message) int {
	f.called++
	f.event = event
	f.notifierID = nid
	f.msg = msg
	return 1
}

type fakePublisher struct {
	called int
	id     int64
}

func (f *fakePublisher) Publish(_ uuid.UUID, _ Event, id int64) { f.called++; f.id = id }

func newBus(t *testing.T) (*Bus, *fakeRecorder, *fakeNotifier, *fakePublisher) {
	t.Helper()
	rec := &fakeRecorder{retID: 42}
	notif := &fakeNotifier{}
	pub := &fakePublisher{}
	return New(rec, notif, pub, zerolog.Nop()), rec, notif, pub
}

func TestEmit_ReleaseFound_PersistsNotifiesAndPublishes(t *testing.T) {
	bus, rec, notif, pub := newBus(t)
	tid := uuid.New()
	bus.Emit(context.Background(), Event{
		UserID: uuid.New(), TopicID: &tid, Type: ReleaseFound,
		Severity: "info", Title: "X", Body: "Y",
	})
	if rec.called != 1 {
		t.Errorf("recorder called %d, want 1", rec.called)
	}
	if rec.got.EventType != string(ReleaseFound) {
		t.Errorf("recorded type %s, want release.found", rec.got.EventType)
	}
	if notif.called != 1 || notif.event != string(ReleaseFound) {
		t.Errorf("notifier called %d event %q", notif.called, notif.event)
	}
	// The message carries what happened, so a rich notifier can mark it
	// (Telegram's icon + severity dot). Both are stamped here — nothing else
	// in the pipeline fills them in.
	if notif.msg.Event != string(ReleaseFound) {
		t.Errorf("msg.Event = %q, want the canonical event type", notif.msg.Event)
	}
	if notif.msg.Severity != "info" {
		t.Errorf("msg.Severity = %q, want info", notif.msg.Severity)
	}
	if pub.called != 1 || pub.id != 42 {
		t.Errorf("publisher called %d id %d, want 1/42", pub.called, pub.id)
	}
}

func TestEmit_EmptySeverity_DefaultsToInfo(t *testing.T) {
	// Producers that don't think in severities (a plain new-release
	// announcement) must still reach a rich notifier as "info", never as an
	// empty string the formatter would have to guess about.
	bus, _, notif, _ := newBus(t)
	tid := uuid.New()
	bus.Emit(context.Background(), Event{
		UserID: uuid.New(), TopicID: &tid, Type: DownloadSubmitted,
		Title: "X", Body: "Y",
	})
	if notif.msg.Severity != "info" {
		t.Errorf("msg.Severity = %q, want info for an unstamped severity", notif.msg.Severity)
	}
	if notif.msg.Event != string(DownloadSubmitted) {
		t.Errorf("msg.Event = %q, want download.submitted", notif.msg.Event)
	}
}

// siteTracker is a tracker with public topic pages.
type siteTracker struct{ registry.Tracker }

func (siteTracker) Name() string { return "events-test-site" }
func (siteTracker) CanParse(raw string) bool {
	return strings.HasPrefix(raw, "https://tracker.example/")
}
func (siteTracker) Domains() []string { return []string{"tracker.example"} }

func init() { registry.RegisterTracker(siteTracker{}) }

// An indexer topic's URL holds the user's API key.
func TestEmit_SecretSourceURL_IsNotSent(t *testing.T) {
	bus, _, notif, _ := newBus(t)
	tid := uuid.New()
	bus.Emit(context.Background(), Event{
		UserID: uuid.New(), TopicID: &tid, Type: ImportBlocked, Title: "X",
		SourceURL: "torznab+https://indexer.example/api?apikey=TEST-SECRET",
	})
	if notif.called != 1 || notif.msg.SourceURL != "" {
		t.Errorf("sent %d messages with SourceURL %q, want one without it", notif.called, notif.msg.SourceURL)
	}
}

func TestEmit_SourceURLSet_PassedToNotifierMessage(t *testing.T) {
	bus, _, notif, _ := newBus(t)
	tid := uuid.New()
	bus.Emit(context.Background(), Event{
		UserID: uuid.New(), TopicID: &tid, Type: ReleaseFound,
		Title: "X", Body: "Y",
		Link:      "http://marauder/topics",
		SourceURL: "https://tracker.example/viewtopic.php?t=1",
	})
	if notif.msg.SourceURL != "https://tracker.example/viewtopic.php?t=1" {
		t.Errorf("msg.SourceURL = %q, want the event's source URL", notif.msg.SourceURL)
	}
	if notif.msg.Link != "http://marauder/topics" {
		t.Errorf("msg.Link = %q, want the Marauder link preserved", notif.msg.Link)
	}
}

func TestEmit_AuthorCommentSet_PassedToNotifierMessage(t *testing.T) {
	bus, _, notif, _ := newBus(t)
	tid := uuid.New()
	bus.Emit(context.Background(), Event{
		UserID: uuid.New(), TopicID: &tid, Type: ReleaseFound,
		Title: "X", Body: "Y",
		AuthorComment: "Added episode 8.",
	})
	if notif.msg.AuthorComment != "Added episode 8." {
		t.Errorf("msg.AuthorComment = %q, want the event's author comment", notif.msg.AuthorComment)
	}
}

func TestEmit_CheckStarted_PublishesOnly(t *testing.T) {
	bus, rec, notif, pub := newBus(t)
	tid := uuid.New()
	bus.Emit(context.Background(), Event{UserID: uuid.New(), TopicID: &tid, Type: CheckStarted})
	if rec.called != 0 {
		t.Errorf("recorder called %d, want 0", rec.called)
	}
	if notif.called != 0 {
		t.Errorf("notifier called %d, want 0", notif.called)
	}
	if pub.called != 1 {
		t.Errorf("publisher called %d, want 1", pub.called)
	}
	if pub.id != 0 {
		t.Errorf("ephemeral publish id %d, want 0", pub.id)
	}
}

func TestEmit_NilSeams_NoPanic(t *testing.T) {
	bus := New(nil, nil, nil, zerolog.Nop())
	tid := uuid.New()
	bus.Emit(context.Background(), Event{UserID: uuid.New(), TopicID: &tid, Type: ReleaseFound})
	// no panic = pass
}
