package users

import (
	"context"
	"encoding/json"
	"net/http"
	"task_manager/internal/usecase"
)

type Usecase interface {
	Register(ctx context.Context, login, password string) (user usecase.UserDTO, err error)
	Login(ctx context.Context, login, password string) (user usecase.UserDTO, err error)
}
type Handler struct {
	usecase Usecase
}

func NewHandler(uc Usecase) *Handler {
	return &Handler{
		usecase: uc,
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// todo err
	}
	result, err := h.usecase.Register(r.Context(), req.Login, req.Password)
	if err != nil {
		// handle SQL no rows error ( not found )
		if err := json.NewEncoder(w).Encode(&loginResponse{
			Success:      false,
			ErrorMessage: err.Error(),
		}); err != nil {
			// todo warn
		}
	}
	resp := registerResponse{
		Success:     true,
		User:        &result.User,
		AccessToken: result.AccessToken,
	}
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		return
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// todo err
	}
	result, err := h.usecase.Login(r.Context(), req.Login, req.Password)
	if err != nil {
		if err := json.NewEncoder(w).Encode(&loginResponse{
			Success:      false,
			ErrorMessage: err.Error(),
		}); err != nil {
			// todo warn
		}
		return
	}
	resp := loginResponse{
		Success:     true,
		User:        &result.User,
		AccessToken: result.AccessToken,
	}
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		return
	}
}
