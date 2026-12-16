package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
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
		links sonarrLinksReader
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
