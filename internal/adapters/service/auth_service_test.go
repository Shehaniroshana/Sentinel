package service_test

import (
	"Sentinel/internal/adapters/service"
	"Sentinel/internal/core/domain"
	"Sentinel/tests/mocks"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthService_Register(t *testing.T) {
	// Setup
	userRepo := new(mocks.UserRepositoryMock)
	tokenRepo := new(mocks.TokenRepositoryMock)
	passwordSvc := new(mocks.PasswordServiceMock)
	tokenSvc := new(mocks.TokenServiceMock)

	authService := service.NewAuthService(userRepo, tokenRepo, passwordSvc, tokenSvc)
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		email := "test@example.com"
		password := "password123"
		hashedPassword := "hashed_password"

		// Expectations
		userRepo.On("GetByEmail", email).Return(nil, nil).Once()
		passwordSvc.On("Hash", password).Return(hashedPassword, nil).Once()
		userRepo.On("Create", mock.AnythingOfType("*domain.User")).Return(nil).Once()

		// Execute
		user, err := authService.Register(ctx, email, password)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, email, user.Email)
		assert.Equal(t, hashedPassword, user.PasswordHash)

		userRepo.AssertExpectations(t)
		passwordSvc.AssertExpectations(t)
	})

	t.Run("UserAlreadyExists", func(t *testing.T) {
		email := "existing@example.com"
		password := "password123"

		existingUser := &domain.User{Email: email}

		// Expectations
		userRepo.On("GetByEmail", email).Return(existingUser, nil).Once()

		// Execute
		user, err := authService.Register(ctx, email, password)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Equal(t, "user already exists", err.Error())

		userRepo.AssertExpectations(t)
	})
}

func TestAuthService_Login(t *testing.T) {
	// Setup
	userRepo := new(mocks.UserRepositoryMock)
	tokenRepo := new(mocks.TokenRepositoryMock)
	passwordSvc := new(mocks.PasswordServiceMock)
	tokenSvc := new(mocks.TokenServiceMock)

	authService := service.NewAuthService(userRepo, tokenRepo, passwordSvc, tokenSvc)
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		email := "test@example.com"
		password := "password123"
		hashedPassword := "hashed_password"
		accessToken := "access_token"
		refreshToken := "refresh_token"

		user := &domain.User{
			ID:           1,
			Email:        email,
			PasswordHash: hashedPassword,
		}

		// Expectations
		userRepo.On("GetByEmail", email).Return(user, nil).Once()
		passwordSvc.On("Compare", hashedPassword, password).Return(nil).Once()
		tokenSvc.On("GenerateAccessToken", user).Return(accessToken, nil).Once()
		tokenSvc.On("GenerateRefreshToken", user).Return(refreshToken, nil).Once()
		tokenRepo.On("Create", mock.MatchedBy(func(t *domain.RefreshToken) bool {
			return t.UserID == user.ID && t.Token == refreshToken
		})).Return(nil).Once()

		// Execute
		retUser, retAccess, retRefresh, err := authService.Login(ctx, email, password)

		// Assert
		assert.NoError(t, err)
		assert.Equal(t, user, retUser)
		assert.Equal(t, accessToken, retAccess)
		assert.Equal(t, refreshToken, retRefresh)

		userRepo.AssertExpectations(t)
		passwordSvc.AssertExpectations(t)
		tokenSvc.AssertExpectations(t)
		tokenRepo.AssertExpectations(t)
	})

	t.Run("InvalidCredentials", func(t *testing.T) {
		email := "test@example.com"
		password := "wrongpassword"
		hashedPassword := "hashed_password"

		user := &domain.User{
			ID:           1,
			Email:        email,
			PasswordHash: hashedPassword,
		}

		// Expectations
		userRepo.On("GetByEmail", email).Return(user, nil).Once()
		passwordSvc.On("Compare", hashedPassword, password).Return(errors.New("crypto/bcrypt: hashedPassword is not the hash of the given password")).Once()

		// Execute
		user, _, _, err := authService.Login(ctx, email, password)

		// Assert
		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Equal(t, "invalid credentials", err.Error())
	})
}
