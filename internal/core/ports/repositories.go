package ports

import "Sentinel/internal/core/domain"

type UserRepository interface {
	Create(user *domain.User) error
	GetByID(id uint) (*domain.User, error)
	GetByEmail(email string) (*domain.User, error)
	Update(user *domain.User) error
}

type TokenRepository interface {
	Create(token *domain.RefreshToken) error
	GetByToken(token string) (*domain.RefreshToken, error)
	Revoke(tokenID uint) error
	DeleteExpired() error
}
