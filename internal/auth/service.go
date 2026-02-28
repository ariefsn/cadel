package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/ariefsn/cadel/pkg/env"
	"github.com/ariefsn/cadel/pkg/helper"
	"github.com/ariefsn/cadel/pkg/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	authRepo models.AuthRepository
	userRepo models.UserRepository
}

func NewAuthService(authRepo models.AuthRepository, userRepo models.UserRepository) models.AuthService {
	return &authService{authRepo: authRepo, userRepo: userRepo}
}

func (s *authService) Login(ctx context.Context, input models.LoginInput) (*models.AuthTokens, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, input.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if !user.IsActive {
		return nil, errors.New("account is inactive")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}
	if err := s.userRepo.UpdateUserLastLogin(ctx, user.ID); err != nil {
		return nil, err
	}
	return s.generateTokens(ctx, user)
}

func (s *authService) Register(ctx context.Context, input models.RegisterInput) (*models.AuthTokens, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to process password")
	}
	user := &models.User{
		ID:           uuid.New().String(),
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		Email:        input.Email,
		PasswordHash: string(hash),
		Role:         models.UserRoleUser,
		IsActive:     true,
	}
	created, err := s.userRepo.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}
	return s.generateTokens(ctx, created)
}

func (s *authService) Logout(ctx context.Context, accessToken string) error {
	// Access tokens are stateless JWTs; the client discards tokens on logout.
	// Optionally revoke any refresh tokens for this session here if needed.
	return nil
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*models.AuthTokens, error) {
	claims, err := helper.JwtVerify[helper.JwtClaims](refreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}
	if !claims.IsRefreshToken() {
		return nil, errors.New("invalid token type")
	}
	stored, err := s.authRepo.GetRefreshTokenByHash(ctx, hashToken(refreshToken))
	if err != nil {
		return nil, errors.New("refresh token not found")
	}
	if stored.RevokedAt != nil {
		return nil, errors.New("refresh token has been revoked")
	}
	if time.Now().After(stored.ExpiresAt) {
		return nil, errors.New("refresh token has expired")
	}
	user, err := s.userRepo.GetUser(ctx, stored.UserID)
	if err != nil {
		return nil, err
	}
	if err := s.authRepo.RevokeRefreshToken(ctx, stored.ID); err != nil {
		return nil, err
	}
	return s.generateTokens(ctx, user)
}

func (s *authService) ChangePassword(ctx context.Context, userID string, input models.ChangePasswordInput) error {
	user, err := s.userRepo.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.CurrentPassword)); err != nil {
		return errors.New("current password is incorrect")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to process password")
	}
	return s.userRepo.UpdateUserPassword(ctx, userID, string(hash))
}

func (s *authService) ForgotPassword(ctx context.Context, email string) (string, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		// Do not reveal whether the email exists.
		return "", nil
	}
	expiry := env.GetEnv().ResetPasswordCodeExpiry
	rawToken := uuid.New().String()
	token := &models.ResetToken{
		ID:        uuid.New().String(),
		UserID:    user.ID,
		TokenHash: hashToken(rawToken),
		ExpiresAt: time.Now().Add(time.Duration(expiry) * time.Minute),
	}
	if _, err := s.authRepo.CreateResetToken(ctx, token); err != nil {
		return "", err
	}
	return rawToken, nil
}

func (s *authService) ResetPassword(ctx context.Context, token, newPassword string) error {
	stored, err := s.authRepo.GetResetTokenByHash(ctx, hashToken(token))
	if err != nil {
		return errors.New("invalid or expired reset token")
	}
	if stored.UsedAt != nil {
		return errors.New("reset token has already been used")
	}
	if time.Now().After(stored.ExpiresAt) {
		return errors.New("reset token has expired")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to process password")
	}
	if err := s.userRepo.UpdateUserPassword(ctx, stored.UserID, string(hash)); err != nil {
		return err
	}
	return s.authRepo.MarkResetTokenUsed(ctx, stored.ID)
}

func (s *authService) generateTokens(ctx context.Context, user *models.User) (*models.AuthTokens, error) {
	jwtEnv := env.GetEnv().Jwt
	now := time.Now()

	accessJti := uuid.New().String()
	accessExp := now.Add(time.Duration(jwtEnv.Expiry) * time.Minute)
	accessToken, err := helper.JwtGenerate(jwt.MapClaims{
		"jti":   accessJti,
		"id":    user.ID,
		"email": user.Email,
		"kind":  string(helper.JwtTokenKindAccess),
		"role":  string(user.Role),
		"exp":   accessExp.Unix(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshJti := uuid.New().String()
	refreshExp := now.Add(time.Duration(jwtEnv.Expiry) * 24 * time.Hour)
	refreshTokenStr, err := helper.JwtGenerate(jwt.MapClaims{
		"jti":   refreshJti,
		"id":    user.ID,
		"email": user.Email,
		"kind":  string(helper.JwtTokenKindRefresh),
		"role":  string(user.Role),
		"exp":   refreshExp.Unix(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	storedRefresh := &models.RefreshToken{
		ID:        refreshJti,
		UserID:    user.ID,
		TokenHash: hashToken(refreshTokenStr),
		ExpiresAt: refreshExp,
	}
	if _, err := s.authRepo.CreateRefreshToken(ctx, storedRefresh); err != nil {
		return nil, err
	}

	return &models.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
	}, nil
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
