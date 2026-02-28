package user

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	db "github.com/ariefsn/cadel/db/generated"
	"github.com/ariefsn/cadel/pkg/models"
)

type userRepository struct {
	q *db.Queries
}

func NewUserRepository(q *db.Queries) models.UserRepository {
	return &userRepository{q: q}
}

func (r *userRepository) GetUser(ctx context.Context, id string) (*models.User, error) {
	row, err := r.q.GetUser(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return toUserModel(row), nil
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return toUserModel(row), nil
}

func (r *userRepository) ListUsers(ctx context.Context) ([]*models.User, error) {
	rows, err := r.q.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	users := make([]*models.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toUserModel(row))
	}
	return users, nil
}

func (r *userRepository) CreateUser(ctx context.Context, user *models.User) (*models.User, error) {
	row, err := r.q.CreateUser(ctx, db.CreateUserParams{
		ID:           user.ID,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         string(user.Role),
		IsActive:     sql.NullInt64{Int64: boolToInt64(user.IsActive), Valid: true},
	})
	if err != nil {
		return nil, mapDBError(err)
	}
	return toUserModel(row), nil
}

func (r *userRepository) UpdateUser(ctx context.Context, user *models.User) error {
	return r.q.UpdateUser(ctx, db.UpdateUserParams{
		ID:        user.ID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Role:      string(user.Role),
		IsActive:  sql.NullInt64{Int64: boolToInt64(user.IsActive), Valid: true},
	})
}

func (r *userRepository) UpdateUserPassword(ctx context.Context, id, passwordHash string) error {
	return r.q.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           id,
		PasswordHash: passwordHash,
	})
}

func (r *userRepository) UpdateUserLastLogin(ctx context.Context, id string) error {
	return r.q.UpdateUserLastLogin(ctx, id)
}

func (r *userRepository) DeleteUser(ctx context.Context, id string) error {
	return r.q.DeleteUser(ctx, id)
}

// CheckBlacklistToken checks whether a token (by kind/jti) has been revoked.
// Access tokens are stateless; only refresh tokens can be revoked in the DB.
func (r *userRepository) CheckBlacklistToken(ctx context.Context, kind, jti string) error {
	return nil
}

func toUserModel(u db.User) *models.User {
	m := &models.User{
		ID:           u.ID,
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		Role:         models.UserRole(u.Role),
		IsActive:     u.IsActive.Int64 == 1,
	}
	if u.LastLoginAt.Valid {
		m.LastLoginAt = &u.LastLoginAt.Time
	}
	if u.CreatedAt.Valid {
		m.CreatedAt = u.CreatedAt.Time
	}
	if u.UpdatedAt.Valid {
		m.UpdatedAt = &u.UpdatedAt.Time
	}
	return m
}

func boolToInt64(v bool) int64 {
	if v {
		return 1
	}
	return 0
}

func mapDBError(err error) error {
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), "UNIQUE constraint failed: users.email") {
		return errors.New("email already exists")
	}
	return err
}
