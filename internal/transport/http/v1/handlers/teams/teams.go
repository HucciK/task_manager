package teams

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"task_manager/internal/core"
)

type Usecase interface {
	Create(ctx context.Context, ownerID int64, name string) (core.Team, error)
	GetUserTeams(ctx context.Context, userID int64) ([]core.Team, error)
	Invite(ctx context.Context, teamID, inviterID, userID int64, role core.TeamRole) error
}

type Handler struct {
	usecase Usecase
}

func NewHandler(uc Usecase) *Handler {
	return &Handler{usecase: uc}
}

func (h *Handler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromCtx(r.Context())
	if !ok {
		encode(w, createTeamResponse{Success: false, ErrorMessage: "unauthorized"})
		return
	}

	var req createTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		encode(w, createTeamResponse{Success: false, ErrorMessage: "invalid request"})
		return
	}

	team, err := h.usecase.Create(r.Context(), userID, req.Name)
	if err != nil {
		encode(w, createTeamResponse{Success: false, ErrorMessage: err.Error()})
		return
	}

	encode(w, createTeamResponse{Success: true, Team: &team})
}

func (h *Handler) GetTeams(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromCtx(r.Context())
	if !ok {
		encode(w, getTeamsResponse{Success: false, ErrorMessage: "unauthorized"})
		return
	}

	teams, err := h.usecase.GetUserTeams(r.Context(), userID)
	if err != nil {
		encode(w, getTeamsResponse{Success: false, ErrorMessage: err.Error()})
		return
	}

	encode(w, getTeamsResponse{Success: true, Teams: teams})
}

func (h *Handler) Invite(w http.ResponseWriter, r *http.Request) {
	inviterID, ok := userIDFromCtx(r.Context())
	if !ok {
		encode(w, inviteResponse{Success: false, ErrorMessage: "unauthorized"})
		return
	}

	teamID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		encode(w, inviteResponse{Success: false, ErrorMessage: "invalid team id"})
		return
	}

	var req inviteRequest
	if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
		encode(w, inviteResponse{Success: false, ErrorMessage: "invalid request"})
		return
	}

	if err = h.usecase.Invite(r.Context(), teamID, inviterID, req.UserID, req.Role); err != nil {
		encode(w, inviteResponse{Success: false, ErrorMessage: err.Error()})
		return
	}

	encode(w, inviteResponse{Success: true})
}

func encode(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// userIDFromCtx — временный хелпер до реализации JWT middleware.
// Middleware положит userID в контекст по этому ключу.
type ctxKey string

const userIDKey ctxKey = "user_id"

func userIDFromCtx(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey).(int64)
	return id, ok
}
