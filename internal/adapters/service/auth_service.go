package service

import (
	"Sentinel/internal/core/domain"
	"Sentinel/internal/core/ports"
	"context"
	"errors"
	"fmt"
	"time"
)

type AuthService struct {
	userRepo    ports.UserRepository
	tokenRepo   ports.TokenRepository
	passwordSvc ports.PasswordService
	tokenSvc    ports.TokenService
}

// Ensure AuthService implements ports.AuthService
var _ ports.AuthService = (*AuthService)(nil)

func NewAuthService(
	userRepo ports.UserRepository,
	tokenRepo ports.TokenRepository,
	passwordSvc ports.PasswordService,
	tokenSvc ports.TokenService,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		tokenRepo:   tokenRepo,
		passwordSvc: passwordSvc,
		tokenSvc:    tokenSvc,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (*domain.User, error) {
	// 1. Check if user exists
	existing, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("error checking existing user: %w", err)
	}
	if existing != nil {
		return nil, errors.New("user already exists")
	}

	// 2. Hash password
	hashedPassword, err := s.passwordSvc.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// 3. Create user
	user := &domain.User{
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         "user", // Default role
		IsVerified:   false,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*domain.User, string, string, error) {
	// 1. Find user
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, "", "", fmt.Errorf("error fetching user: %w", err)
	}
	if user == nil {
		return nil, "", "", errors.New("invalid credentials")
	}

	// 2. Verify password
	if err := s.passwordSvc.Compare(user.PasswordHash, password); err != nil {
		return nil, "", "", errors.New("invalid credentials")
	}

	// 3. Generate tokens
	accessToken, err := s.tokenSvc.GenerateAccessToken(user)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshTokenString, err := s.tokenSvc.GenerateRefreshToken(user)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// 4. Save refresh token to DB (stateful tracking)
	refreshToken := &domain.RefreshToken{
		UserID:  user.ID,
		Token:   refreshTokenString,
		Revoked: false,
		// This expiry should match the JWTT expiry, ideally pass it from tokenSvc or config
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour), // Hardcoded for now, should align with config
	}

	if err := s.tokenRepo.Create(refreshToken); err != nil {
		return nil, "", "", fmt.Errorf("failed to save refresh token: %w", err)
	}

	return user, accessToken, refreshTokenString, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshTokenString string) (string, string, error) {
	// 1. Validate JWT structure
	userID, err := s.tokenSvc.ValidateRefreshToken(refreshTokenString)
	if err != nil {
		return "", "", fmt.Errorf("invalid token signature: %w", err)
	}

	// 2. Check DB for revocation state
	storedToken, err := s.tokenRepo.GetByToken(refreshTokenString)
	if err != nil {
		return "", "", fmt.Errorf("error verifying token state: %w", err)
	}
	if storedToken == nil || storedToken.Revoked {
		return "", "", errors.New("token revoked or not found")
	}

	// 3. Get User
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return "", "", fmt.Errorf("error fetching user: %w", err)
	}
	if user == nil {
		return "", "", errors.New("user not found")
	}

	// 4. Rotate Token (Security Best Practice)
	// Revoke old token
	if err := s.tokenRepo.Revoke(storedToken.ID); err != nil {
		return "", "", fmt.Errorf("failed to revoke old token: %w", err)
	}

	// Issue new tokens
	newAccessToken, err := s.tokenSvc.GenerateAccessToken(user)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	newRefreshTokenString, err := s.tokenSvc.GenerateRefreshToken(user)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Save new refresh token
	newRefreshToken := &domain.RefreshToken{
		UserID:    user.ID,
		Token:     newRefreshTokenString,
		Revoked:   false,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	if err := s.tokenRepo.Create(newRefreshToken); err != nil {
		return "", "", fmt.Errorf("failed to save new refresh token: %w", err)
	}

	return newAccessToken, newRefreshTokenString, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshTokenString string) error {
	// Validate logic could be optional here if we just want to revoke by string match
	storedToken, err := s.tokenRepo.GetByToken(refreshTokenString)
	if err != nil {
		return err
	}
	if storedToken == nil {
		return nil // Already effectively logged out
	}

	return s.tokenRepo.Revoke(storedToken.ID)
}
