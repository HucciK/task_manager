package user

import (
	"context"
	"encoding/json"
	"net/http"

	"task_manager/internal/usecase"
)

type Usecase interface {
	Register(ctx context.Context, login, password string) (usecase.UserDTO, error)
	Login(ctx context.Context, login, password string) (usecase.UserDTO, error)
}

type Handler struct {
	usecase Usecase
}

func NewHandler(uc Usecase) *Handler {
	return &Handler{usecase: uc}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		encode(w, registerResponse{Success: false, ErrorMessage: "invalid request"})
		return
	}

	result, err := h.usecase.Register(r.Context(), req.Login, req.Password)
	if err != nil {
		encode(w, registerResponse{Success: false, ErrorMessage: err.Error()})
		return
	}

	encode(w, registerResponse{
		Success:     true,
		User:        &result.User,
		AccessToken: result.AccessToken,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		encode(w, loginResponse{Success: false, ErrorMessage: "invalid request"})
		return
	}

	result, err := h.usecase.Login(r.Context(), req.Login, req.Password)
	if err != nil {
		encode(w, loginResponse{Success: false, ErrorMessage: err.Error()})
		return
	}

	encode(w, loginResponse{
		Success:     true,
		User:        &result.User,
		AccessToken: result.AccessToken,
	})
}

func encode(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}