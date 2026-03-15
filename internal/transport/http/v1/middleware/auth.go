package middleware

import (
	"context"
	"net/http"
	"task_manager/internal/core"
)

type AuthService interface {
	ParseToken(token string) (uint64, error)
}

type AuthMiddleware struct {
	service AuthService
}

func NewAuthMiddleware(service AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		service: service,
	}
}

func (a *AuthMiddleware) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		userID, err := a.service.ParseToken(header)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), core.UserIDKey, userID)))
	})
}
