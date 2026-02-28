package auth

import (
	"context"
	"database/sql"
	"errors"

	db "github.com/ariefsn/cadel/db/generated"
	"github.com/ariefsn/cadel/pkg/models"
)

type authRepository struct {
	q *db.Queries
}

func NewAuthRepository(q *db.Queries) models.AuthRepository {
	return &authRepository{q: q}
}

func (r *authRepository) GetRefreshToken(ctx context.Context, id string) (*models.RefreshToken, error) {
	row, err := r.q.GetRefreshToken(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("token not found")
		}
		return nil, err
	}
	return toRefreshTokenModel(row), nil
}

func (r *authRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	row, err := r.q.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("token not found")
		}
		return nil, err
	}
	return toRefreshTokenModel(row), nil
}

func (r *authRepository) CreateRefreshToken(ctx context.Context, token *models.RefreshToken) (*models.RefreshToken, error) {
	row, err := r.q.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		ID:        token.ID,
		UserID:    token.UserID,
		TokenHash: token.TokenHash,
		ExpiresAt: token.ExpiresAt,
	})
	if err != nil {
		return nil, err
	}
	return toRefreshTokenModel(row), nil
}

func (r *authRepository) RevokeRefreshToken(ctx context.Context, id string) error {
	return r.q.RevokeRefreshToken(ctx, id)
}

func (r *authRepository) DeleteRefreshToken(ctx context.Context, id string) error {
	return r.q.DeleteRefreshToken(ctx, id)
}

func (r *authRepository) DeleteExpiredRefreshTokens(ctx context.Context) error {
	return r.q.DeleteExpiredRefreshTokens(ctx)
}

func (r *authRepository) GetResetToken(ctx context.Context, id string) (*models.ResetToken, error) {
	row, err := r.q.GetResetToken(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("reset token not found")
		}
		return nil, err
	}
	return toResetTokenModel(row), nil
}

func (r *authRepository) GetResetTokenByHash(ctx context.Context, tokenHash string) (*models.ResetToken, error) {
	row, err := r.q.GetResetTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("reset token not found")
		}
		return nil, err
	}
	return toResetTokenModel(row), nil
}

func (r *authRepository) CreateResetToken(ctx context.Context, token *models.ResetToken) (*models.ResetToken, error) {
	row, err := r.q.CreateResetToken(ctx, db.CreateResetTokenParams{
		ID:        token.ID,
		UserID:    token.UserID,
		TokenHash: token.TokenHash,
		ExpiresAt: token.ExpiresAt,
	})
	if err != nil {
		return nil, err
	}
	return toResetTokenModel(row), nil
}

func (r *authRepository) MarkResetTokenUsed(ctx context.Context, id string) error {
	return r.q.MarkResetTokenUsed(ctx, id)
}

func (r *authRepository) DeleteResetToken(ctx context.Context, id string) error {
	return r.q.DeleteResetToken(ctx, id)
}

func (r *authRepository) DeleteExpiredResetTokens(ctx context.Context) error {
	return r.q.DeleteExpiredResetTokens(ctx)
}

func toRefreshTokenModel(t db.RefreshToken) *models.RefreshToken {
	m := &models.RefreshToken{
		ID:        t.ID,
		UserID:    t.UserID,
		TokenHash: t.TokenHash,
		ExpiresAt: t.ExpiresAt,
	}
	if t.RevokedAt.Valid {
		m.RevokedAt = &t.RevokedAt.Time
	}
	if t.CreatedAt.Valid {
		m.CreatedAt = &t.CreatedAt.Time
	}
	return m
}

func toResetTokenModel(t db.ResetToken) *models.ResetToken {
	m := &models.ResetToken{
		ID:        t.ID,
		UserID:    t.UserID,
		TokenHash: t.TokenHash,
		ExpiresAt: t.ExpiresAt,
	}
	if t.UsedAt.Valid {
		m.UsedAt = &t.UsedAt.Time
	}
	if t.CreatedAt.Valid {
		m.CreatedAt = &t.CreatedAt.Time
	}
	return m
}
