package teams

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"task_manager/internal/core"
)

type Usecase interface {
	Create(ctx context.Context, ownerID uint64, name string) (core.Team, error)
	GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error)
	Invite(ctx context.Context, invite core.TeamInvite) error
}

type Handler struct {
	usecase Usecase
}

func NewHandler(uc Usecase) *Handler {
	return &Handler{usecase: uc}
}

func (h *Handler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	userID, ok := core.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		encode(w, createTeamResponse{Success: false, ErrorMessage: "unauthorized"})
		return
	}

	var req createTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encode(w, createTeamResponse{Success: false, ErrorMessage: "invalid request"})
		return
	}
	if req.Name == "" {
		w.WriteHeader(http.StatusBadRequest)
		encode(w, createTeamResponse{Success: false, ErrorMessage: "name is required"})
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
	userID, ok := core.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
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
	inviterID, ok := core.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		encode(w, inviteResponse{Success: false, ErrorMessage: fmt.Errorf("%w: unauthorized", core.ErrInvalidRequest).Error()})
		return
	}
	teamID, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encode(w, inviteResponse{Success: false, ErrorMessage: fmt.Errorf("%w: unparsable team id", core.ErrInvalidRequest).Error()})
		return
	}
	var req inviteRequest
	if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encode(w, inviteResponse{Success: false, ErrorMessage: fmt.Errorf("%w: can't read request body", core.ErrInvalidRequest).Error()})
		return
	}
	invite := core.TeamInvite{
		TeamID:    teamID,
		InviterID: inviterID,
		InviteeID: req.UserID,
		Role:      req.Role,
	}
	if err = h.usecase.Invite(r.Context(), invite); err != nil {
		encode(w, inviteResponse{Success: false, ErrorMessage: fmt.Errorf("%w: %w", core.ErrInvalidRequest, err).Error()})
		return
	}

	encode(w, inviteResponse{Success: true})
}

func encode(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
