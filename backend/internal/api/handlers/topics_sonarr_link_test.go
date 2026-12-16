package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/domain"
)

type fakeLinksReader struct {
	link *domain.SonarrLink
	err  error
}

func (f fakeLinksReader) Get(context.Context, uuid.UUID) (*domain.SonarrLink, error) {
	if f.link == nil && f.err == nil {
		return nil, repo.ErrNotFound
	}
	return f.link, f.err
}

func (f fakeLinksReader) ListForUser(context.Context, uuid.UUID) (map[uuid.UUID]*domain.SonarrLink, error) {
	if f.link == nil {
		return nil, f.err
	}
	return map[uuid.UUID]*domain.SonarrLink{f.link.TopicID: f.link}, f.err
}

func (f fakeLinksReader) SetNormalizeTitle(context.Context, uuid.UUID, uuid.UUID, bool) error {
	return f.err
}

func (f fakeLinksReader) Assign(context.Context, uuid.UUID, *domain.SonarrLink) error { return f.err }

func (f fakeLinksReader) Detach(context.Context, uuid.UUID, uuid.UUID) error { return f.err }

// listedTopicStore returns one topic from ListForUser.
type listedTopicStore struct {
	fakeTopicStore
	topic domain.Topic
}

func (s *listedTopicStore) ListForUser(context.Context, uuid.UUID) ([]*domain.Topic, error) {
	t := s.topic
	return []*domain.Topic{&t}, nil
}

// The linked series is extra information: a topic without one, and a failed
// read, must both still return the topic.
func TestTopics_SonarrLinkInResponses(t *testing.T) {
	id := uuid.New()
	link := &domain.SonarrLink{TopicID: id, Series: domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show"}}
	cases := map[string]struct {
		links sonarrLinksStore
		want  string
	}{
		"linked":       {fakeLinksReader{link: link}, "TEST Show"},
		"not linked":   {fakeLinksReader{}, ""},
		"read failure": {fakeLinksReader{err: errors.New("db down")}, ""},
		"not wired":    {nil, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			topic := domain.Topic{ID: id, DisplayName: "TEST topic"}
			h := &Topics{Topics: &listedTopicStore{fakeTopicStore{getByID: &topic}, topic}, Links: tc.links, BaseURL: "http://test"}
			check := func(got *domain.Topic) {
				t.Helper()
				title := ""
				if got.SonarrLink != nil {
					title = got.SonarrLink.Series.Title
				}
				if got.ID != id || title != tc.want {
					t.Errorf("topic %s with series %q, want %s with %q", got.ID, title, id, tc.want)
				}
			}

			w := httptest.NewRecorder()
			h.List(w, authedReq(t, uuid.New(), nil))
			var list struct{ Topics []*domain.Topic }
			if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || w.Code != http.StatusOK || len(list.Topics) != 1 {
				t.Fatalf("list: status %d, err %v, body %s", w.Code, err, w.Body.String())
			}
			check(list.Topics[0])

			w = httptest.NewRecorder()
			h.Get(w, withURLParam(authedReq(t, uuid.New(), nil), "id", id.String()))
			var one domain.Topic
			if err := json.Unmarshal(w.Body.Bytes(), &one); err != nil || w.Code != http.StatusOK {
				t.Fatalf("get: status %d, err %v, body %s", w.Code, err, w.Body.String())
			}
			check(&one)
		})
	}
}

// recordingLinks records the stored title choice.
type recordingLinks struct {
	fakeLinksReader
	topicID, userID uuid.UUID
	choice          bool
	calls           int
}

func (f *recordingLinks) SetNormalizeTitle(_ context.Context, topicID, userID uuid.UUID, on bool) error {
	f.calls++
	f.topicID, f.userID, f.choice = topicID, userID, on
	return f.err
}

func TestTopicsUpdateSonarr(t *testing.T) {
	id, user := uuid.New(), uuid.New()
	cases := map[string]struct {
		id     string
		body   map[string]any
		err    error
		status int
		want   bool
		calls  int
	}{
		"on":            {id.String(), map[string]any{"normalize_title": true}, nil, http.StatusNoContent, true, 1},
		"off":           {id.String(), map[string]any{"normalize_title": false}, nil, http.StatusNoContent, false, 1},
		"no value":      {id.String(), map[string]any{}, nil, http.StatusBadRequest, false, 0},
		"no link":       {id.String(), map[string]any{"normalize_title": true}, repo.ErrNotFound, http.StatusNotFound, true, 1},
		"database down": {id.String(), map[string]any{"normalize_title": true}, errors.New("db down"), http.StatusInternalServerError, true, 1},
		"bad id":        {"nope", map[string]any{"normalize_title": true}, nil, http.StatusBadRequest, false, 0},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			links := &recordingLinks{fakeLinksReader: fakeLinksReader{err: tc.err}}
			h := &Topics{Links: links, BaseURL: "http://test"}
			w := httptest.NewRecorder()
			h.UpdateSonarr(w, withURLParam(authedReq(t, user, tc.body), "id", tc.id))
			if w.Code != tc.status || links.calls != tc.calls {
				t.Fatalf("status %d after %d store calls, want %d after %d; body %s", w.Code, links.calls, tc.status, tc.calls, w.Body.String())
			}
			if strings.Contains(w.Body.String(), "db down") {
				t.Errorf("the response carries the database error: %s", w.Body.String())
			}
			if tc.calls == 0 {
				return
			}
			if links.topicID != id || links.userID != user {
				t.Errorf("stored for topic %s user %s", links.topicID, links.userID)
			}
			if links.choice != tc.want {
				t.Errorf("choice = %v, want %v", links.choice, tc.want)
			}
		})
	}
}
