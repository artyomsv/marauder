package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/db/repo"
)

type fakeChangelogStore struct {
	seen   string
	err    error
	marked string
	user   uuid.UUID
}

func (f *fakeChangelogStore) ChangelogSeen(_ context.Context, id uuid.UUID) (string, error) {
	f.user = id
	return f.seen, f.err
}

func (f *fakeChangelogStore) MarkChangelogSeen(_ context.Context, id uuid.UUID, version string) error {
	f.user, f.marked = id, version
	return f.err
}

func TestChangelogSeen(t *testing.T) {
	for name, tc := range map[string]struct {
		store    fakeChangelogStore
		wantCode int
		wantBody string
	}{
		"recorded":      {fakeChangelogStore{seen: "1.37.0"}, http.StatusOK, `"version":"1.37.0"`},
		"none recorded": {fakeChangelogStore{}, http.StatusOK, `"version":""`},
		"unknown user":  {fakeChangelogStore{err: repo.ErrNotFound}, http.StatusNotFound, "user not found"},
		"store fails":   {fakeChangelogStore{err: errors.New("TEST")}, http.StatusInternalServerError, ""},
	} {
		t.Run(name, func(t *testing.T) {
			store := tc.store
			uid := uuid.New()
			w := httptest.NewRecorder()
			(&Changelog{Store: &store, BaseURL: "http://x"}).Seen(w, authedReq(t, uid, nil))
			if w.Code != tc.wantCode || !strings.Contains(w.Body.String(), tc.wantBody) {
				t.Errorf("got %d %s, want %d with %q", w.Code, w.Body.String(), tc.wantCode, tc.wantBody)
			}
			if store.user != uid {
				t.Errorf("read user %s, want the caller %s", store.user, uid)
			}
		})
	}
}

func TestChangelogMarkSeen(t *testing.T) {
	for name, tc := range map[string]struct {
		body       any
		storeErr   error
		wantCode   int
		wantMarked string
	}{
		"valid":         {changelogSeen{Version: "1.37.0"}, nil, http.StatusNoContent, "1.37.0"},
		"empty":         {changelogSeen{}, nil, http.StatusBadRequest, ""},
		"two parts":     {changelogSeen{Version: "1.37"}, nil, http.StatusBadRequest, ""},
		"with a prefix": {changelogSeen{Version: "v1.37.0"}, nil, http.StatusBadRequest, ""},
		"pre-release":   {changelogSeen{Version: "1.37.0-rc1"}, nil, http.StatusBadRequest, ""},
		"newline":       {changelogSeen{Version: "1.37.0\n"}, nil, http.StatusBadRequest, ""},
		"too long":      {changelogSeen{Version: "1.37.99999999999"}, nil, http.StatusBadRequest, ""},
		"not an object": {"1.37.0", nil, http.StatusBadRequest, ""},
		"store fails":   {changelogSeen{Version: "1.37.0"}, errors.New("TEST"), http.StatusInternalServerError, "1.37.0"},
	} {
		t.Run(name, func(t *testing.T) {
			store := &fakeChangelogStore{err: tc.storeErr}
			w := httptest.NewRecorder()
			(&Changelog{Store: store, BaseURL: "http://x"}).MarkSeen(w, authedReq(t, uuid.New(), tc.body))
			if w.Code != tc.wantCode {
				t.Errorf("status = %d, want %d; body=%s", w.Code, tc.wantCode, w.Body.String())
			}
			if store.marked != tc.wantMarked {
				t.Errorf("marked %q, want %q", store.marked, tc.wantMarked)
			}
		})
	}
}

func TestChangelog_RefusesACallerWithoutClaims(t *testing.T) {
	store := &fakeChangelogStore{}
	h := &Changelog{Store: store, BaseURL: "http://x"}
	for name, handle := range map[string]http.HandlerFunc{"seen": h.Seen, "mark": h.MarkSeen} {
		w := httptest.NewRecorder()
		handle(w, httptest.NewRequest(http.MethodPut, "/", strings.NewReader(`{"version":"1.37.0"}`)))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want 401", name, w.Code)
		}
	}
	if store.marked != "" {
		t.Errorf("marked %q for nobody", store.marked)
	}
}
