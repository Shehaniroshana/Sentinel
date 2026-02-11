package repository

import (
	"Sentinel/internal/core/domain"
	"Sentinel/internal/core/ports"
	"errors"
	"time"

	"gorm.io/gorm"
)

type GormTokenRepository struct {
	DB *gorm.DB
}

// Ensure GormTokenRepository implements ports.TokenRepository
var _ ports.TokenRepository = (*GormTokenRepository)(nil)

func NewTokenRepository(db *gorm.DB) *GormTokenRepository {
	return &GormTokenRepository{DB: db}
}

func (r *GormTokenRepository) Create(token *domain.RefreshToken) error {
	return r.DB.Create(token).Error
}

func (r *GormTokenRepository) GetByToken(token string) (*domain.RefreshToken, error) {
	var refreshToken domain.RefreshToken
	if err := r.DB.Where("token = ?", token).First(&refreshToken).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &refreshToken, nil
}

func (r *GormTokenRepository) Revoke(tokenID uint) error {
	return r.DB.Model(&domain.RefreshToken{}).Where("id = ?", tokenID).Update("revoked", true).Error
}

func (r *GormTokenRepository) DeleteExpired() error {
	return r.DB.Where("expires_at < ?", time.Now()).Delete(&domain.RefreshToken{}).Error
}
