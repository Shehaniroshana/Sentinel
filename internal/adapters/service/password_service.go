package service

import (
	"Sentinel/internal/core/ports"

	"golang.org/x/crypto/bcrypt"
)

type BcryptPasswordService struct{}

// Ensure BcryptPasswordService implements ports.PasswordService
var _ ports.PasswordService = (*BcryptPasswordService)(nil)

func NewPasswordService() *BcryptPasswordService {
	return &BcryptPasswordService{}
}

func (s *BcryptPasswordService) Hash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func (s *BcryptPasswordService) Compare(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
