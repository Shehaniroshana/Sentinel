package ports

import (
	"Sentinel/internal/core/domain"
	"context"
)

type AuthService interface {
	Register(ctx context.Context, email, password string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (*domain.User, string, string, error) // Returns User, AccessToken, RefreshToken, Error
	Refresh(ctx context.Context, refreshToken string) (string, string, error)                // Returns New AccessToken, New RefreshToken, Error
	Logout(ctx context.Context, refreshToken string) error
}

type PasswordService interface {
	Hash(password string) (string, error)
	Compare(hashedPassword, password string) error
}

type TokenService interface {
	GenerateAccessToken(user *domain.User) (string, error)
	GenerateRefreshToken(user *domain.User) (string, error)
	ValidateAccessToken(tokenString string) (uint, error)
	ValidateRefreshToken(tokenString string) (uint, error) // Returns UserID or error
}
