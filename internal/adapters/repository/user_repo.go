package repository

import (
	"Sentinel/internal/core/domain"
	"Sentinel/internal/core/ports"
	"errors"

	"gorm.io/gorm"
)

type GormUserRepository struct {
	DB *gorm.DB
}

// Ensure at compile time that GormUserRepository implements ports.UserRepository
var _ ports.UserRepository = (*GormUserRepository)(nil)

func NewUserRepository(db *gorm.DB) *GormUserRepository {
	return &GormUserRepository{DB: db}
}

func (r *GormUserRepository) Create(user *domain.User) error {
	return r.DB.Create(user).Error
}

func (r *GormUserRepository) GetByID(id uint) (*domain.User, error) {
	var user domain.User
	if err := r.DB.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil, nil if user not found, or handle as error depending on preference
		}
		return nil, err
	}
	return &user, nil
}

func (r *GormUserRepository) GetByEmail(email string) (*domain.User, error) {
	var user domain.User
	if err := r.DB.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *GormUserRepository) Update(user *domain.User) error {
	return r.DB.Save(user).Error
}
