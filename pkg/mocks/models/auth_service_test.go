package models

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	authpkg "github.com/ariefsn/cadel/internal/auth"
	"github.com/ariefsn/cadel/pkg/helper"
	"github.com/ariefsn/cadel/pkg/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

func testHashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func testBcryptHash(password string) string {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	return string(hash)
}

// Login tests

func TestAuthService_Login_Success(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	email := "test@example.com"
	password := "testpassword123"

	user := &models.User{
		ID:           "user-id-1",
		Email:        email,
		PasswordHash: testBcryptHash(password),
		IsActive:     true,
		Role:         models.UserRoleUser,
	}

	userRepo.EXPECT().GetUserByEmail(mock.Anything, email).Return(user, nil).Once()
	userRepo.EXPECT().UpdateUserLastLogin(mock.Anything, user.ID).Return(nil).Once()
	authRepo.EXPECT().CreateRefreshToken(mock.Anything, mock.Anything).Return(&models.RefreshToken{
		ID:        "refresh-id-1",
		UserID:    user.ID,
		TokenHash: "somehash",
		ExpiresAt: time.Now().Add(time.Hour),
	}, nil).Once()

	tokens, err := svc.Login(ctx, models.LoginInput{Email: email, Password: password})

	assert.NoError(t, err)
	assert.NotNil(t, tokens)
	assert.NotEmpty(t, tokens.AccessToken)
	assert.NotEmpty(t, tokens.RefreshToken)
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	email := "notfound@example.com"

	userRepo.EXPECT().GetUserByEmail(mock.Anything, email).Return(nil, errors.New("user not found")).Once()

	tokens, err := svc.Login(ctx, models.LoginInput{Email: email, Password: "any"})

	assert.Error(t, err)
	assert.Equal(t, "invalid credentials", err.Error())
	assert.Nil(t, tokens)
}

func TestAuthService_Login_UserInactive(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	email := "inactive@example.com"

	user := &models.User{
		ID:           "user-id-2",
		Email:        email,
		PasswordHash: testBcryptHash("password"),
		IsActive:     false,
		Role:         models.UserRoleUser,
	}

	userRepo.EXPECT().GetUserByEmail(mock.Anything, email).Return(user, nil).Once()

	tokens, err := svc.Login(ctx, models.LoginInput{Email: email, Password: "password"})

	assert.Error(t, err)
	assert.Equal(t, "account is inactive", err.Error())
	assert.Nil(t, tokens)
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	email := "test@example.com"

	user := &models.User{
		ID:           "user-id-1",
		Email:        email,
		PasswordHash: testBcryptHash("correctpassword"),
		IsActive:     true,
		Role:         models.UserRoleUser,
	}

	userRepo.EXPECT().GetUserByEmail(mock.Anything, email).Return(user, nil).Once()

	tokens, err := svc.Login(ctx, models.LoginInput{Email: email, Password: "wrongpassword"})

	assert.Error(t, err)
	assert.Equal(t, "invalid credentials", err.Error())
	assert.Nil(t, tokens)
}

func TestAuthService_Login_UpdateLastLoginError(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	email := "test@example.com"
	password := "testpassword"

	user := &models.User{
		ID:           "user-id-1",
		Email:        email,
		PasswordHash: testBcryptHash(password),
		IsActive:     true,
		Role:         models.UserRoleUser,
	}

	userRepo.EXPECT().GetUserByEmail(mock.Anything, email).Return(user, nil).Once()
	userRepo.EXPECT().UpdateUserLastLogin(mock.Anything, user.ID).Return(errors.New("db error")).Once()

	tokens, err := svc.Login(ctx, models.LoginInput{Email: email, Password: password})

	assert.Error(t, err)
	assert.Nil(t, tokens)
}

// Register tests

func TestAuthService_Register_Success(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	input := models.RegisterInput{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john@example.com",
		Password:  "securepassword123",
	}

	createdUser := &models.User{
		ID:        "new-user-id",
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Email:     input.Email,
		Role:      models.UserRoleUser,
		IsActive:  true,
	}

	userRepo.EXPECT().CreateUser(mock.Anything, mock.Anything).Return(createdUser, nil).Once()
	authRepo.EXPECT().CreateRefreshToken(mock.Anything, mock.Anything).Return(&models.RefreshToken{
		ID:        "refresh-id-new",
		UserID:    createdUser.ID,
		TokenHash: "refreshhash",
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}, nil).Once()

	tokens, err := svc.Register(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, tokens)
	assert.NotEmpty(t, tokens.AccessToken)
	assert.NotEmpty(t, tokens.RefreshToken)
}

func TestAuthService_Register_CreateUserError(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	input := models.RegisterInput{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "securepassword123",
	}

	userRepo.EXPECT().CreateUser(mock.Anything, mock.Anything).Return(nil, errors.New("email already exists")).Once()

	tokens, err := svc.Register(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, tokens)
}

// Logout tests

func TestAuthService_Logout_AlwaysSucceeds(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	err := svc.Logout(ctx, "any-access-token")

	assert.NoError(t, err)
}

// RefreshToken tests

func TestAuthService_RefreshToken_Success(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	userID := "user-id-1"
	refreshExp := time.Now().Add(24 * time.Hour)

	refreshTokenStr, err := helper.JwtGenerate(jwt.MapClaims{
		"jti":   "refresh-jti-1",
		"id":    userID,
		"email": "test@example.com",
		"kind":  "refresh",
		"role":  "USER",
		"exp":   refreshExp.Unix(),
	})
	assert.NoError(t, err)

	tokenHash := testHashToken(refreshTokenStr)
	storedToken := &models.RefreshToken{
		ID:        "refresh-jti-1",
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: refreshExp,
		RevokedAt: nil,
	}
	user := &models.User{
		ID:       userID,
		Email:    "test@example.com",
		Role:     models.UserRoleUser,
		IsActive: true,
	}

	authRepo.EXPECT().GetRefreshTokenByHash(mock.Anything, tokenHash).Return(storedToken, nil).Once()
	userRepo.EXPECT().GetUser(mock.Anything, userID).Return(user, nil).Once()
	authRepo.EXPECT().RevokeRefreshToken(mock.Anything, storedToken.ID).Return(nil).Once()
	authRepo.EXPECT().CreateRefreshToken(mock.Anything, mock.Anything).Return(&models.RefreshToken{
		ID:        "new-refresh-id",
		UserID:    userID,
		TokenHash: "new-hash",
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}, nil).Once()

	tokens, err := svc.RefreshToken(ctx, refreshTokenStr)

	assert.NoError(t, err)
	assert.NotNil(t, tokens)
	assert.NotEmpty(t, tokens.AccessToken)
	assert.NotEmpty(t, tokens.RefreshToken)
}

func TestAuthService_RefreshToken_InvalidJWT(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	tokens, err := svc.RefreshToken(ctx, "invalid.jwt.token")

	assert.Error(t, err)
	assert.Equal(t, "invalid refresh token", err.Error())
	assert.Nil(t, tokens)
}

func TestAuthService_RefreshToken_WrongTokenKind(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()

	accessTokenStr, err := helper.JwtGenerate(jwt.MapClaims{
		"jti":   "access-jti-1",
		"id":    "user-id-1",
		"email": "test@example.com",
		"kind":  "access",
		"role":  "USER",
		"exp":   time.Now().Add(time.Hour).Unix(),
	})
	assert.NoError(t, err)

	tokens, err := svc.RefreshToken(ctx, accessTokenStr)

	assert.Error(t, err)
	assert.Equal(t, "invalid token type", err.Error())
	assert.Nil(t, tokens)
}

func TestAuthService_RefreshToken_TokenNotFound(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	refreshExp := time.Now().Add(24 * time.Hour)

	refreshTokenStr, err := helper.JwtGenerate(jwt.MapClaims{
		"jti":   "refresh-jti-2",
		"id":    "user-id-1",
		"email": "test@example.com",
		"kind":  "refresh",
		"role":  "USER",
		"exp":   refreshExp.Unix(),
	})
	assert.NoError(t, err)

	authRepo.EXPECT().GetRefreshTokenByHash(mock.Anything, mock.Anything).Return(nil, errors.New("token not found")).Once()

	tokens, err := svc.RefreshToken(ctx, refreshTokenStr)

	assert.Error(t, err)
	assert.Equal(t, "refresh token not found", err.Error())
	assert.Nil(t, tokens)
}

func TestAuthService_RefreshToken_Revoked(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	refreshExp := time.Now().Add(24 * time.Hour)

	refreshTokenStr, err := helper.JwtGenerate(jwt.MapClaims{
		"jti":   "refresh-jti-3",
		"id":    "user-id-1",
		"email": "test@example.com",
		"kind":  "refresh",
		"role":  "USER",
		"exp":   refreshExp.Unix(),
	})
	assert.NoError(t, err)

	revokedAt := time.Now().Add(-time.Hour)
	storedToken := &models.RefreshToken{
		ID:        "refresh-jti-3",
		UserID:    "user-id-1",
		TokenHash: testHashToken(refreshTokenStr),
		ExpiresAt: refreshExp,
		RevokedAt: &revokedAt,
	}

	authRepo.EXPECT().GetRefreshTokenByHash(mock.Anything, mock.Anything).Return(storedToken, nil).Once()

	tokens, err := svc.RefreshToken(ctx, refreshTokenStr)

	assert.Error(t, err)
	assert.Equal(t, "refresh token has been revoked", err.Error())
	assert.Nil(t, tokens)
}

func TestAuthService_RefreshToken_Expired(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	// Use a future exp so the JWT itself is valid, but the stored token ExpiresAt is in the past
	refreshExp := time.Now().Add(24 * time.Hour)

	refreshTokenStr, err := helper.JwtGenerate(jwt.MapClaims{
		"jti":   "refresh-jti-4",
		"id":    "user-id-1",
		"email": "test@example.com",
		"kind":  "refresh",
		"role":  "USER",
		"exp":   refreshExp.Unix(),
	})
	assert.NoError(t, err)

	storedToken := &models.RefreshToken{
		ID:        "refresh-jti-4",
		UserID:    "user-id-1",
		TokenHash: testHashToken(refreshTokenStr),
		ExpiresAt: time.Now().Add(-time.Hour), // already expired in DB
		RevokedAt: nil,
	}

	authRepo.EXPECT().GetRefreshTokenByHash(mock.Anything, mock.Anything).Return(storedToken, nil).Once()

	tokens, err := svc.RefreshToken(ctx, refreshTokenStr)

	assert.Error(t, err)
	assert.Equal(t, "refresh token has expired", err.Error())
	assert.Nil(t, tokens)
}

// ChangePassword tests

func TestAuthService_ChangePassword_Success(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	userID := "user-id-1"
	currentPassword := "oldpassword123"

	user := &models.User{
		ID:           userID,
		Email:        "user@example.com",
		PasswordHash: testBcryptHash(currentPassword),
		IsActive:     true,
		Role:         models.UserRoleUser,
	}

	userRepo.EXPECT().GetUser(mock.Anything, userID).Return(user, nil).Once()
	userRepo.EXPECT().UpdateUserPassword(mock.Anything, userID, mock.Anything).Return(nil).Once()

	err := svc.ChangePassword(ctx, userID, models.ChangePasswordInput{
		CurrentPassword: currentPassword,
		NewPassword:     "newpassword456",
	})

	assert.NoError(t, err)
}

func TestAuthService_ChangePassword_UserNotFound(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	userID := "nonexistent"

	userRepo.EXPECT().GetUser(mock.Anything, userID).Return(nil, errors.New("user not found")).Once()

	err := svc.ChangePassword(ctx, userID, models.ChangePasswordInput{
		CurrentPassword: "old",
		NewPassword:     "new",
	})

	assert.Error(t, err)
}

func TestAuthService_ChangePassword_WrongCurrentPassword(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	userID := "user-id-1"

	user := &models.User{
		ID:           userID,
		PasswordHash: testBcryptHash("actualpassword"),
		IsActive:     true,
		Role:         models.UserRoleUser,
	}

	userRepo.EXPECT().GetUser(mock.Anything, userID).Return(user, nil).Once()

	err := svc.ChangePassword(ctx, userID, models.ChangePasswordInput{
		CurrentPassword: "wrongpassword",
		NewPassword:     "newpassword456",
	})

	assert.Error(t, err)
	assert.Equal(t, "current password is incorrect", err.Error())
}

// ForgotPassword tests

func TestAuthService_ForgotPassword_UserNotFound_Silent(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	email := "notfound@example.com"

	userRepo.EXPECT().GetUserByEmail(mock.Anything, email).Return(nil, errors.New("user not found")).Once()

	result, err := svc.ForgotPassword(ctx, email)

	assert.NoError(t, err)
	assert.Empty(t, result)
}

func TestAuthService_ForgotPassword_Success(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	email := "user@example.com"

	user := &models.User{
		ID:    "user-id-1",
		Email: email,
		Role:  models.UserRoleUser,
	}

	authRepo.EXPECT().CreateResetToken(mock.Anything, mock.Anything).Return(&models.ResetToken{
		ID:        "reset-token-id",
		UserID:    user.ID,
		TokenHash: "resethash",
		ExpiresAt: time.Now().Add(30 * time.Minute),
	}, nil).Once()
	userRepo.EXPECT().GetUserByEmail(mock.Anything, email).Return(user, nil).Once()

	result, err := svc.ForgotPassword(ctx, email)

	assert.NoError(t, err)
	assert.NotEmpty(t, result)
}

// ResetPassword tests

func TestAuthService_ResetPassword_TokenNotFound(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()

	authRepo.EXPECT().GetResetTokenByHash(mock.Anything, mock.Anything).Return(nil, errors.New("not found")).Once()

	err := svc.ResetPassword(ctx, "invalid-token", "newpassword123")

	assert.Error(t, err)
	assert.Equal(t, "invalid or expired reset token", err.Error())
}

func TestAuthService_ResetPassword_TokenAlreadyUsed(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	usedAt := time.Now().Add(-time.Hour)
	storedToken := &models.ResetToken{
		ID:        "reset-id-1",
		UserID:    "user-id-1",
		TokenHash: "hash",
		ExpiresAt: time.Now().Add(time.Hour),
		UsedAt:    &usedAt,
	}

	authRepo.EXPECT().GetResetTokenByHash(mock.Anything, mock.Anything).Return(storedToken, nil).Once()

	err := svc.ResetPassword(ctx, "some-token", "newpassword123")

	assert.Error(t, err)
	assert.Equal(t, "reset token has already been used", err.Error())
}

func TestAuthService_ResetPassword_TokenExpired(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	storedToken := &models.ResetToken{
		ID:        "reset-id-2",
		UserID:    "user-id-1",
		TokenHash: "hash",
		ExpiresAt: time.Now().Add(-time.Hour), // expired
		UsedAt:    nil,
	}

	authRepo.EXPECT().GetResetTokenByHash(mock.Anything, mock.Anything).Return(storedToken, nil).Once()

	err := svc.ResetPassword(ctx, "some-token", "newpassword123")

	assert.Error(t, err)
	assert.Equal(t, "reset token has expired", err.Error())
}

func TestAuthService_ResetPassword_Success(t *testing.T) {
	authRepo := NewAuthRepositoryMock(t)
	userRepo := NewUserRepositoryMock(t)
	svc := authpkg.NewAuthService(authRepo, userRepo)

	ctx := context.Background()
	userID := "user-id-1"
	storedToken := &models.ResetToken{
		ID:        "reset-id-3",
		UserID:    userID,
		TokenHash: "hash",
		ExpiresAt: time.Now().Add(time.Hour),
		UsedAt:    nil,
	}

	authRepo.EXPECT().GetResetTokenByHash(mock.Anything, mock.Anything).Return(storedToken, nil).Once()
	userRepo.EXPECT().UpdateUserPassword(mock.Anything, userID, mock.Anything).Return(nil).Once()
	authRepo.EXPECT().MarkResetTokenUsed(mock.Anything, storedToken.ID).Return(nil).Once()

	err := svc.ResetPassword(ctx, "valid-token", "newpassword123")

	assert.NoError(t, err)
}
