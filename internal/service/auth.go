package service

import (
	"context"
	"task_manager/internal/core"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	signKey []byte
	// todo config
}

func NewAuthService() *AuthService {
	return &AuthService{}
}

func (s *AuthService) GenerateToken(ctx context.Context, user core.User) (string, error) {
	t := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    "task_manager",
		ExpiresAt: jwt.NewNumericDate(t.Add(1 * time.Minute)),
		IssuedAt:  jwt.NewNumericDate(t),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.signKey)
	if err != nil {
		return "", err
	}
	return token, nil
}
