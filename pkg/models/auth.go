package models

import (
	"context"
	"time"
)

type RefreshToken struct {
	ID        string     `json:"id" validate:"required"`
	UserID    string     `json:"userId" validate:"required"`
	TokenHash string     `json:"tokenHash" validate:"required"`
	ExpiresAt time.Time  `json:"expiresAt"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"`
	CreatedAt *time.Time `json:"createdAt,omitempty"`
}

type ResetToken struct {
	ID        string     `json:"id" validate:"required"`
	UserID    string     `json:"userId" validate:"required"`
	TokenHash string     `json:"tokenHash" validate:"required"`
	ExpiresAt time.Time  `json:"expiresAt"`
	UsedAt    *time.Time `json:"usedAt,omitempty"`
	CreatedAt *time.Time `json:"createdAt,omitempty"`
}

type AuthTokens struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type LoginInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RegisterInput struct {
	FirstName string `json:"firstName" validate:"required"`
	LastName  string `json:"lastName" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
}

type ChangePasswordInput struct {
	CurrentPassword string `json:"currentPassword" validate:"required"`
	NewPassword     string `json:"newPassword" validate:"required,min=8"`
}

type AuthRepository interface {
	GetRefreshToken(ctx context.Context, id string) (*RefreshToken, error)
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*RefreshToken, error)
	CreateRefreshToken(ctx context.Context, token *RefreshToken) (*RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, id string) error
	DeleteRefreshToken(ctx context.Context, id string) error
	DeleteExpiredRefreshTokens(ctx context.Context) error
	GetResetToken(ctx context.Context, id string) (*ResetToken, error)
	GetResetTokenByHash(ctx context.Context, tokenHash string) (*ResetToken, error)
	CreateResetToken(ctx context.Context, token *ResetToken) (*ResetToken, error)
	MarkResetTokenUsed(ctx context.Context, id string) error
	DeleteResetToken(ctx context.Context, id string) error
	DeleteExpiredResetTokens(ctx context.Context) error
}

type AuthService interface {
	Login(ctx context.Context, input LoginInput) (*AuthTokens, error)
	Register(ctx context.Context, input RegisterInput) (*AuthTokens, error)
	Logout(ctx context.Context, accessToken string) error
	RefreshToken(ctx context.Context, refreshToken string) (*AuthTokens, error)
	ChangePassword(ctx context.Context, userID string, input ChangePasswordInput) error
	ForgotPassword(ctx context.Context, email string) (string, error)
	ResetPassword(ctx context.Context, token, newPassword string) error
}
