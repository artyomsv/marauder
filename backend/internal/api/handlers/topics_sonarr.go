package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/problem"
	"github.com/artyomsv/marauder/backend/internal/sonarr"
)

// The Sonarr series of a topic, chosen by its owner (artyomsv/marauder#284).

// sonarrLibrary reads the Sonarr instances a user owns. *sonarr.Library
// satisfies it.
type sonarrLibrary interface {
	List(ctx context.Context, userID uuid.UUID) ([]sonarr.InstanceLibrary, error)
	Find(ctx context.Context, userID, instanceID uuid.UUID, tvdbID int) (domain.SonarrSeries, error)
	Preview(ctx context.Context, userID, instanceID uuid.UUID, tvdbID int, req sonarr.TitleRequest) (domain.SonarrSeries, sonarr.TitleResult, error)
}

// deliveredFiles reads the file list of a topic's newest delivery, nil when
// unknown, and opens a new watch of its import. *repo.Deliveries satisfies it.
type deliveredFiles interface {
	ReopenImport(ctx context.Context, topicID, userID uuid.UUID) error
	LatestFiles(ctx context.Context, topicID uuid.UUID, excludeInfohash string) ([]domain.TorrentFile, error)
}

// sonarrChoiceReq names a series by its TVDB id and the instance that has it.
type sonarrChoiceReq struct {
	InstanceID     uuid.UUID `json:"instance_id"`
	TVDBID         int       `json:"tvdb_id"`
	NormalizeTitle bool      `json:"normalize_title"`
}

// updateSonarrReq is the body of PUT /topics/{id}/sonarr. Without a series it
// changes only the title setting of the current link. The pointer tells an
// absent setting, which is refused, from an explicit false.
type updateSonarrReq struct {
	InstanceID     *uuid.UUID `json:"instance_id"`
	TVDBID         *int       `json:"tvdb_id"`
	NormalizeTitle *bool      `json:"normalize_title"`
}

type sonarrSeriesView struct {
	TVDBID int    `json:"tvdb_id"`
	Title  string `json:"title"`
	Year   int    `json:"year"`
	// Type is the numbering mode: standard, daily or anime.
	Type string `json:"type"`
}

type sonarrLibraryView struct {
	InstanceID   uuid.UUID          `json:"instance_id"`
	InstanceName string             `json:"instance_name"`
	Unreachable  bool               `json:"unreachable"`
	Series       []sonarrSeriesView `json:"series"`
}

type sonarrPreviewView struct {
	// TopicTitle stands in for the tracker title, which is not stored: the
	// user may have renamed the topic.
	TopicTitle string           `json:"topic_title"`
	Series     sonarrSeriesView `json:"series"`
	// Title is the proposed name, empty when the torrent keeps its own.
	// Result says why (the sonarr.Title* constants).
	Title     string `json:"title"`
	Result    string `json:"result"`
	Numbering string `json:"numbering"`
	Gaps      bool   `json:"gaps"`
	// CustomFormats match the proposed name in Sonarr; LostFormats match only
	// the topic title.
	CustomFormats []string `json:"custom_formats"`
	LostFormats   []string `json:"lost_formats"`
	// FilesKnown is false when no delivered file list exists, so the episodes
	// are read from the tracker title only.
	FilesKnown bool `json:"files_known"`
}

func toSonarrSeriesView(s domain.SonarrSeries) sonarrSeriesView {
	return sonarrSeriesView{TVDBID: s.TVDBID, Title: s.Title, Year: s.Year, Type: s.Type}
}

// sonarrChoiceProblem maps a library error to a response. The cause of the
// last two is logged and not sent: it can name an internal host.
func (h *Topics) sonarrChoiceProblem(err error) *problem.Error {
	switch {
	case errors.Is(err, sonarr.ErrUnknownInstance):
		return problem.ErrUnprocessable("this Sonarr instance is not available to you")
	case errors.Is(err, sonarr.ErrUnknownSeries):
		return problem.ErrUnprocessable("this Sonarr instance does not have the series")
	case errors.Is(err, sonarr.ErrInstances):
		h.Log.Error().Err(err).Msg("read sonarr instances failed")
		return problem.ErrInternal("could not read the Sonarr instances")
	}
	h.Log.Warn().Err(err).Msg("read sonarr series failed")
	return problem.ErrBadGateway("Sonarr did not answer")
}

// chosenLink looks the choice up in Sonarr and builds the link, without its
// topic id.
func (h *Topics) chosenLink(ctx context.Context, userID uuid.UUID, req sonarrChoiceReq) (*domain.SonarrLink, *problem.Error) {
	series, err := h.Library.Find(ctx, userID, req.InstanceID, req.TVDBID)
	if err != nil {
		return nil, h.sonarrChoiceProblem(err)
	}
	return &domain.SonarrLink{InstanceID: req.InstanceID, Series: series, NormalizeTitle: req.NormalizeTitle}, nil
}

// topicRequest reads the caller and the {id} of a topic request.
func topicRequest(r *http.Request) (userID, topicID uuid.UUID, perr *problem.Error) {
	userID, uerr := currentUserID(r)
	if uerr != nil {
		return uuid.Nil, uuid.Nil, problem.ErrUnauthorized("not signed in")
	}
	topicID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, uuid.Nil, problem.ErrBadRequest("invalid id")
	}
	return userID, topicID, nil
}

// SonarrSeries handles GET /sonarr/series: the series of every Sonarr instance
// the caller owns. An empty list means the caller has no instance.
func (h *Topics) SonarrSeries(w http.ResponseWriter, r *http.Request) {
	uid, perr := currentUserID(r)
	if perr != nil {
		problem.Write(w, r, h.BaseURL, perr)
		return
	}
	list, err := h.Library.List(r.Context(), uid)
	if err != nil {
		h.Log.Error().Err(err).Msg("list sonarr instances failed")
		problem.Write(w, r, h.BaseURL, problem.ErrInternal("could not read the Sonarr instances"))
		return
	}
	out := make([]sonarrLibraryView, 0, len(list))
	for _, inst := range list {
		view := sonarrLibraryView{
			InstanceID: inst.InstanceID, InstanceName: inst.Name, Unreachable: inst.Unreachable,
			Series: make([]sonarrSeriesView, 0, len(inst.Series)),
		}
		for _, s := range inst.Series {
			view.Series = append(view.Series, toSonarrSeriesView(s))
		}
		out = append(out, view)
	}
	writeJSON(w, http.StatusOK, map[string]any{"instances": out})
}

// UpdateSonarr handles PUT /topics/{id}/sonarr: link the topic to a chosen
// series, or change only the title setting. 404 for a topic that is not the
// caller's and, without a chosen series, for one without a link.
func (h *Topics) UpdateSonarr(w http.ResponseWriter, r *http.Request) {
	uid, id, perr := topicRequest(r)
	if perr != nil {
		problem.Write(w, r, h.BaseURL, perr)
		return
	}
	var req updateSonarrReq
	if jerr := json.NewDecoder(r.Body).Decode(&req); jerr != nil {
		problem.Write(w, r, h.BaseURL, problem.ErrBadRequest("invalid JSON"))
		return
	}
	if req.NormalizeTitle == nil {
		problem.Write(w, r, h.BaseURL, problem.ErrBadRequest("normalize_title is required"))
		return
	}
	if (req.InstanceID == nil) != (req.TVDBID == nil) {
		problem.Write(w, r, h.BaseURL, problem.ErrBadRequest("instance_id and tvdb_id belong together"))
		return
	}

	var err error
	if req.InstanceID == nil {
		err = h.Links.SetNormalizeTitle(r.Context(), id, uid, *req.NormalizeTitle)
	} else {
		link, cerr := h.chosenLink(r.Context(), uid, sonarrChoiceReq{
			InstanceID: *req.InstanceID, TVDBID: *req.TVDBID, NormalizeTitle: *req.NormalizeTitle,
		})
		if cerr != nil {
			problem.Write(w, r, h.BaseURL, cerr)
			return
		}
		link.TopicID = id
		err = h.Links.Assign(r.Context(), uid, link)
	}
	h.writeLinkResult(w, r, id, err)
}

// DeleteSonarr handles DELETE /topics/{id}/sonarr: remove the link and keep
// Marauder from linking the topic again by itself.
func (h *Topics) DeleteSonarr(w http.ResponseWriter, r *http.Request) {
	uid, id, perr := topicRequest(r)
	if perr != nil {
		problem.Write(w, r, h.BaseURL, perr)
		return
	}
	h.writeLinkResult(w, r, id, h.Links.Detach(r.Context(), id, uid))
}

// writeLinkResult answers a write to a topic's link.
func (h *Topics) writeLinkResult(w http.ResponseWriter, r *http.Request, topicID uuid.UUID, err error) {
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, repo.ErrNotFound):
		problem.Write(w, r, h.BaseURL, problem.ErrNotFound("topic not found, or it has no linked Sonarr series"))
	default:
		h.Log.Error().Err(err).Str("topic_id", topicID.String()).Msg("store sonarr link failed")
		problem.Write(w, r, h.BaseURL, problem.ErrInternal("could not save the Sonarr setting"))
	}
}

// PreviewSonarr handles GET /topics/{id}/sonarr/preview?instance_id=&tvdb_id=:
// the name a delivery of the topic would get with that series. It is built
// from the newest delivery, because the next one is not known yet.
func (h *Topics) PreviewSonarr(w http.ResponseWriter, r *http.Request) {
	uid, id, perr := topicRequest(r)
	if perr != nil {
		problem.Write(w, r, h.BaseURL, perr)
		return
	}
	instanceID, ierr := uuid.Parse(r.URL.Query().Get("instance_id"))
	tvdbID, terr := strconv.Atoi(r.URL.Query().Get("tvdb_id"))
	if ierr != nil || terr != nil {
		problem.Write(w, r, h.BaseURL, problem.ErrBadRequest("instance_id and tvdb_id are required"))
		return
	}
	topic, err := h.Topics.GetByID(r.Context(), id, &uid)
	if errors.Is(err, repo.ErrNotFound) {
		problem.Write(w, r, h.BaseURL, problem.ErrNotFound("topic not found"))
		return
	}
	var files []domain.TorrentFile
	if err == nil {
		files, err = h.Files.LatestFiles(r.Context(), id, "")
	}
	if err != nil {
		h.Log.Error().Err(err).Str("topic_id", id.String()).Msg("read topic for the sonarr preview failed")
		problem.Write(w, r, h.BaseURL, problem.ErrInternal("could not read the topic"))
		return
	}
	series, res, err := h.Library.Preview(r.Context(), uid, instanceID, tvdbID, sonarr.TitleRequest{
		TopicID: id, TrackerTitle: topic.DisplayName, Files: files,
		// The form checks the client itself, because it can change there.
		ClientCanName: true,
	})
	if err != nil {
		problem.Write(w, r, h.BaseURL, h.sonarrChoiceProblem(err))
		return
	}
	writeJSON(w, http.StatusOK, sonarrPreviewView{
		TopicTitle: topic.DisplayName, Series: toSonarrSeriesView(series),
		Title: res.Title, Result: res.Result, Numbering: res.Numbering, Gaps: res.Gaps,
		CustomFormats: append([]string{}, res.Formats...), LostFormats: append([]string{}, res.LostFormats...),
		FilesKnown: files != nil,
	})
}

// RecheckSonarr handles POST /topics/{id}/sonarr/recheck: ask Sonarr again
// about the topic's newest finished download.
func (h *Topics) RecheckSonarr(w http.ResponseWriter, r *http.Request) {
	uid, id, perr := topicRequest(r)
	if perr != nil {
		problem.Write(w, r, h.BaseURL, perr)
		return
	}
	err := h.Files.ReopenImport(r.Context(), id, uid)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, repo.ErrNotFound):
		problem.Write(w, r, h.BaseURL, problem.ErrNotFound("there is no finished download to ask Sonarr about"))
	default:
		h.Log.Error().Err(err).Str("topic_id", id.String()).Msg("reopen sonarr import failed")
		problem.Write(w, r, h.BaseURL, problem.ErrInternal("could not ask Sonarr again"))
	}
}
