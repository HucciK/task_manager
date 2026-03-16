package service

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"task_manager/internal/core"
)

var ErrInvalidToken = errors.New("invalid token")

type claims struct {
	UserID uint64 `json:"user_id"`
	jwt.RegisteredClaims
}

type AuthService struct {
	signKey    []byte
	expiration time.Duration
}

func NewAuthService(signKey string, expiration time.Duration) *AuthService {
	return &AuthService{
		signKey:    []byte(signKey),
		expiration: expiration,
	}
}

func (s *AuthService) GenerateToken(_ context.Context, user core.User) (string, error) {
	now := time.Now()
	c := claims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "task_manager",
			ExpiresAt: jwt.NewNumericDate(now.Add(s.expiration)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.signKey)
}

func (s *AuthService) ParseToken(tokenStr string) (uint64, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return s.signKey, nil
	})
	if err != nil || !token.Valid {
		return 0, ErrInvalidToken
	}

	c, ok := token.Claims.(*claims)
	if !ok {
		return 0, ErrInvalidToken
	}

	return c.UserID, nil
}
