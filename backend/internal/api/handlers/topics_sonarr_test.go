package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/sonarr"
)

var testChosenSeries = domain.SonarrSeries{ID: 7, TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "standard"}

// fakeLibrary knows one series and records the preview request.
type fakeLibrary struct {
	err     error
	list    []sonarr.InstanceLibrary
	title   sonarr.TitleResult
	userID  uuid.UUID
	request sonarr.TitleRequest
}

func (f *fakeLibrary) List(_ context.Context, userID uuid.UUID) ([]sonarr.InstanceLibrary, error) {
	f.userID = userID
	return f.list, f.err
}

func (f *fakeLibrary) Find(_ context.Context, userID, _ uuid.UUID, _ int) (domain.SonarrSeries, error) {
	f.userID = userID
	return testChosenSeries, f.err
}

func (f *fakeLibrary) Preview(_ context.Context, userID, _ uuid.UUID, _ int, req sonarr.TitleRequest) (domain.SonarrSeries, sonarr.TitleResult, error) {
	f.userID, f.request = userID, req
	return testChosenSeries, f.title, f.err
}

// assignedLinks records writes of the chosen series.
type assignedLinks struct {
	fakeLinksReader
	assigned *domain.SonarrLink
	userID   uuid.UUID
	detached uuid.UUID
}

func (f *assignedLinks) Assign(_ context.Context, userID uuid.UUID, l *domain.SonarrLink) error {
	f.userID, f.assigned = userID, l
	return f.err
}

func (f *assignedLinks) Detach(_ context.Context, topicID, userID uuid.UUID) error {
	f.userID, f.detached = userID, topicID
	return f.err
}

type fakeFiles struct {
	files []domain.TorrentFile
	err   error
}

func (f fakeFiles) LatestFiles(context.Context, uuid.UUID, string) ([]domain.TorrentFile, error) {
	return f.files, f.err
}

func (f fakeFiles) ReopenImport(context.Context, uuid.UUID, uuid.UUID) error { return f.err }

func TestTopicsRecheckSonarr(t *testing.T) {
	for want, err := range map[int]error{
		http.StatusNoContent:           nil,
		http.StatusNotFound:            repo.ErrNotFound,
		http.StatusInternalServerError: errInternalHost,
	} {
		w := httptest.NewRecorder()
		h := &Topics{Files: fakeFiles{err: err}, BaseURL: "http://test"}
		h.RecheckSonarr(w, withURLParam(authedReq(t, uuid.New(), nil), "id", uuid.NewString()))
		if w.Code != want || strings.Contains(w.Body.String(), "internal-host") {
			t.Errorf("status %d, want %d; body %s", w.Code, want, w.Body.String())
		}
	}
}

// errInternalHost stands for an error text that must not reach the caller.
var errInternalHost = errors.New("dial http://internal-host:8989")

func TestTopicsUpdateSonarr_ChosenSeries(t *testing.T) {
	id, user, instance := uuid.New(), uuid.New(), uuid.New()
	choice := map[string]any{"instance_id": instance, "tvdb_id": 700, "normalize_title": true}
	cases := map[string]struct {
		body     map[string]any
		findErr  error
		storeErr error
		status   int
		stored   bool
	}{
		"linked":              {choice, nil, nil, http.StatusNoContent, true},
		"not my topic":        {choice, nil, repo.ErrNotFound, http.StatusNotFound, true},
		"database down":       {choice, nil, errInternalHost, http.StatusInternalServerError, true},
		"unknown instance":    {choice, sonarr.ErrUnknownInstance, nil, http.StatusUnprocessableEntity, false},
		"unknown series":      {choice, sonarr.ErrUnknownSeries, nil, http.StatusUnprocessableEntity, false},
		"sonarr down":         {choice, errInternalHost, nil, http.StatusBadGateway, false},
		"settings unreadable": {choice, fmt.Errorf("%w: %w", sonarr.ErrInstances, errInternalHost), nil, http.StatusInternalServerError, false},
		"half a choice":       {map[string]any{"tvdb_id": 700, "normalize_title": true}, nil, nil, http.StatusBadRequest, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			links := &assignedLinks{fakeLinksReader: fakeLinksReader{err: tc.storeErr}}
			library := &fakeLibrary{err: tc.findErr}
			h := &Topics{Links: links, Library: library, BaseURL: "http://test"}
			w := httptest.NewRecorder()
			h.UpdateSonarr(w, withURLParam(authedReq(t, user, tc.body), "id", id.String()))
			if w.Code != tc.status || (links.assigned != nil) != tc.stored {
				t.Fatalf("status %d, stored %+v; want %d, %v; body %s", w.Code, links.assigned, tc.status, tc.stored, w.Body.String())
			}
			if strings.Contains(w.Body.String(), "internal-host") {
				t.Errorf("the response carries the cause: %s", w.Body.String())
			}
			if !tc.stored {
				return
			}
			want := domain.SonarrLink{TopicID: id, InstanceID: instance, Series: testChosenSeries, NormalizeTitle: true}
			if *links.assigned != want || links.userID != user || library.userID != user {
				t.Errorf("stored %+v for %s, want %+v for %s", *links.assigned, links.userID, want, user)
			}
		})
	}
}

func TestTopicsDeleteSonarr(t *testing.T) {
	id, user := uuid.New(), uuid.New()
	for want, err := range map[int]error{
		http.StatusNoContent:           nil,
		http.StatusNotFound:            repo.ErrNotFound,
		http.StatusInternalServerError: errInternalHost,
	} {
		links := &assignedLinks{fakeLinksReader: fakeLinksReader{err: err}}
		w := httptest.NewRecorder()
		(&Topics{Links: links, BaseURL: "http://test"}).DeleteSonarr(w, withURLParam(authedReq(t, user, nil), "id", id.String()))
		if w.Code != want || links.detached != id || links.userID != user {
			t.Errorf("status %d for topic %s user %s, want %d", w.Code, links.detached, links.userID, want)
		}
	}
	w := httptest.NewRecorder()
	(&Topics{BaseURL: "http://test"}).DeleteSonarr(w, withURLParam(authedReq(t, user, nil), "id", "nope"))
	if w.Code != http.StatusBadRequest {
		t.Errorf("bad id: status %d", w.Code)
	}
}

func TestTopicsSonarrSeries(t *testing.T) {
	user := uuid.New()
	library := &fakeLibrary{list: []sonarr.InstanceLibrary{
		{InstanceID: uuid.New(), Name: "TEST main", Series: []domain.SonarrSeries{testChosenSeries}},
		{InstanceID: uuid.New(), Name: "TEST down", Unreachable: true},
	}}
	h := &Topics{Library: library, BaseURL: "http://test"}
	w := httptest.NewRecorder()
	h.SonarrSeries(w, authedReq(t, user, nil))
	var got struct{ Instances []sonarrLibraryView }
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK || len(got.Instances) != 2 {
		t.Fatalf("status %d, err %v, body %s", w.Code, err, w.Body.String())
	}
	first := got.Instances[0]
	if library.userID != user || first.InstanceName != "TEST main" || len(first.Series) != 1 ||
		first.Series[0] != (sonarrSeriesView{TVDBID: 700, Title: "TEST Show", Year: 1970, Type: "standard"}) {
		t.Errorf("first = %+v for user %s", first, library.userID)
	}
	// The form reads the length, so an empty list must not be null.
	if second := got.Instances[1]; !second.Unreachable || second.Series == nil {
		t.Errorf("second = %+v", second)
	}

	library.err = errInternalHost
	w = httptest.NewRecorder()
	h.SonarrSeries(w, authedReq(t, user, nil))
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "internal-host") {
		t.Errorf("status %d, body %s", w.Code, w.Body.String())
	}
}

func TestTopicsPreviewSonarr(t *testing.T) {
	id, user := uuid.New(), uuid.New()
	query := "?tvdb_id=700&instance_id=" + uuid.NewString()
	topic := &domain.Topic{ID: id, DisplayName: "TEST topic"}
	cases := map[string]struct {
		query      string
		topic      *domain.Topic
		topicErr   error
		files      fakeFiles
		libraryErr error
		status     int
		filesKnown bool
	}{
		"files known":   {query: query, topic: topic, files: fakeFiles{files: []domain.TorrentFile{{Path: "S01E01.mkv"}}}, status: http.StatusOK, filesKnown: true},
		"files unknown": {query: query, topic: topic, status: http.StatusOK},
		"no series":     {query: "", topic: topic, status: http.StatusBadRequest},
		"not my topic":  {query: query, topicErr: repo.ErrNotFound, status: http.StatusNotFound},
		"database down": {query: query, topic: topic, files: fakeFiles{err: errInternalHost}, status: http.StatusInternalServerError},
		"sonarr down":   {query: query, topic: topic, libraryErr: errInternalHost, status: http.StatusBadGateway},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			library := &fakeLibrary{err: tc.libraryErr, title: sonarr.TitleResult{
				Title: "TEST Show S01E01", Result: sonarr.TitleSet, Numbering: "S01E01", Formats: []string{"TEST format"},
			}}
			h := &Topics{Topics: &ownedTopicStore{topic: tc.topic, err: tc.topicErr}, Files: tc.files, Library: library, BaseURL: "http://test"}
			req := withURLParam(authedReq(t, user, nil), "id", id.String())
			req.URL.RawQuery = strings.TrimPrefix(tc.query, "?")
			w := httptest.NewRecorder()
			h.PreviewSonarr(w, req)
			if w.Code != tc.status || strings.Contains(w.Body.String(), "internal-host") {
				t.Fatalf("status %d, want %d; body %s", w.Code, tc.status, w.Body.String())
			}
			if tc.status != http.StatusOK {
				return
			}
			var got sonarrPreviewView
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			want := sonarrPreviewView{
				TopicTitle: "TEST topic", Series: toSonarrSeriesView(testChosenSeries), Title: "TEST Show S01E01",
				Result: sonarr.TitleSet, Numbering: "S01E01", FilesKnown: tc.filesKnown,
				CustomFormats: []string{"TEST format"}, LostFormats: []string{},
			}
			if !reflect.DeepEqual(got, want) || library.request.TrackerTitle != "TEST topic" || len(library.request.Files) != len(tc.files.files) {
				t.Errorf("got %+v from %+v, want %+v", got, library.request, want)
			}
		})
	}
}

// ownedTopicStore answers GetByID like the repository does for its owner.
type ownedTopicStore struct {
	fakeTopicStore
	topic *domain.Topic
	err   error
}

func (s *ownedTopicStore) GetByID(context.Context, uuid.UUID, *uuid.UUID) (*domain.Topic, error) {
	return s.topic, s.err
}

// The series is checked before the topic exists, so a bad choice creates none.
func TestTopicsCreate_ChosenSeries(t *testing.T) {
	user, instance := uuid.New(), uuid.New()
	for name, tc := range map[string]struct {
		findErr, storeErr error
		status            int
		linked            bool
	}{
		"linked":          {nil, nil, http.StatusCreated, true},
		"unknown series":  {sonarr.ErrUnknownSeries, nil, http.StatusUnprocessableEntity, false},
		"link not stored": {nil, errInternalHost, http.StatusCreated, false},
	} {
		t.Run(name, func(t *testing.T) {
			links := &assignedLinks{fakeLinksReader: fakeLinksReader{err: tc.storeErr}}
			h := &Topics{Topics: &fakeTopicStore{}, Links: links, Library: &fakeLibrary{err: tc.findErr}, BaseURL: "http://test"}
			w := httptest.NewRecorder()
			h.Create(w, authedReq(t, user, createTopicReq{
				URL:    "fake-create://topic/sonarr",
				Sonarr: &sonarrChoiceReq{InstanceID: instance, TVDBID: 700, NormalizeTitle: true},
			}))
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d; body %s", w.Code, tc.status, w.Body.String())
			}
			if tc.status != http.StatusCreated {
				if links.assigned != nil {
					t.Error("a link was stored for a topic that was not created")
				}
				return
			}
			var got domain.Topic
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if (got.SonarrLink != nil) != tc.linked {
				t.Errorf("link in the response = %+v, want linked = %v", got.SonarrLink, tc.linked)
			}
			if l := links.assigned; l == nil || l.TopicID != got.ID || l.InstanceID != instance || !l.NormalizeTitle || links.userID != user {
				t.Errorf("stored %+v for %s", l, links.userID)
			}
		})
	}
}
