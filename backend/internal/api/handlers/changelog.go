package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/problem"
)

// changelogVersion is a release version, X.Y.Z. The CHECK constraint of
// migration 0028 has the same rule.
var changelogVersion = regexp.MustCompile(`^[0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}$`)

// changelogBodyLimit is far above the only valid body, one short version.
const changelogBodyLimit = 1 << 10

// changelogStore is the consumer seam over *repo.Users.
type changelogStore interface {
	ChangelogSeen(ctx context.Context, id uuid.UUID) (string, error)
	MarkChangelogSeen(ctx context.Context, id uuid.UUID, version string) error
}

// Changelog is the handler group for /auth/me/changelog-seen: the newest
// release the signed-in user has seen in the "What's new" dialog. It is stored
// on the server so that the dialog opens once per user, not once per browser.
// It is not a field of /auth/me because the app keeps that answer in
// localStorage and does not ask for it again.
type Changelog struct {
	Store   changelogStore
	BaseURL string
	Log     zerolog.Logger
}

type changelogSeenView struct {
	// Version is empty while nothing is recorded for the user.
	Version string `json:"version"`
}

type markChangelogSeenReq struct {
	Version string `json:"version"`
}

// Seen handles GET /auth/me/changelog-seen.
func (h *Changelog) Seen(w http.ResponseWriter, r *http.Request) {
	uid, perr := currentUserID(r)
	if perr != nil {
		problem.Write(w, r, h.BaseURL, perr)
		return
	}
	version, err := h.Store.ChangelogSeen(r.Context(), uid)
	if errors.Is(err, repo.ErrNotFound) {
		problem.Write(w, r, h.BaseURL, problem.ErrNotFound("user not found"))
		return
	}
	if err != nil {
		h.Log.Error().Err(err).Str("user_id", uid.String()).Msg("read changelog marker failed")
		problem.Write(w, r, h.BaseURL, problem.ErrInternal("could not read the changelog marker"))
		return
	}
	writeJSON(w, http.StatusOK, changelogSeenView{Version: version})
}

// MarkSeen handles PUT /auth/me/changelog-seen. The stored version only moves
// forward; an older one is accepted and changes nothing.
func (h *Changelog) MarkSeen(w http.ResponseWriter, r *http.Request) {
	uid, perr := currentUserID(r)
	if perr != nil {
		problem.Write(w, r, h.BaseURL, perr)
		return
	}
	var req markChangelogSeenReq
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, changelogBodyLimit))
	if err := dec.Decode(&req); err != nil {
		problem.Write(w, r, h.BaseURL, problem.ErrBadRequest("invalid JSON"))
		return
	}
	// Decode stops after the first value: anything that follows it is refused.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		problem.Write(w, r, h.BaseURL, problem.ErrBadRequest("invalid JSON"))
		return
	}
	if !changelogVersion.MatchString(req.Version) {
		problem.Write(w, r, h.BaseURL, problem.ErrBadRequest("version must be X.Y.Z"))
		return
	}
	if err := h.Store.MarkChangelogSeen(r.Context(), uid, req.Version); err != nil {
		h.Log.Error().Err(err).Str("user_id", uid.String()).Msg("write changelog marker failed")
		problem.Write(w, r, h.BaseURL, problem.ErrInternal("could not record the changelog marker"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
