package models

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"time"
)

type UserRole string

const (
	UserRoleAdmin UserRole = "ADMIN"
	UserRoleUser  UserRole = "USER"
)

func (e UserRole) MarshalGQL(w io.Writer) {
	fmt.Fprint(w, strconv.Quote(string(e)))
}

func (e *UserRole) UnmarshalGQL(v interface{}) error {
	str, ok := v.(string)
	if !ok {
		return fmt.Errorf("enums must be strings")
	}
	*e = UserRole(str)
	switch *e {
	case UserRoleAdmin, UserRoleUser:
		return nil
	default:
		return fmt.Errorf("%s is not a valid UserRole", str)
	}
}

type User struct {
	ID           string     `json:"id" validate:"required"`
	FirstName    string     `json:"firstName" validate:"required"`
	LastName     string     `json:"lastName" validate:"required"`
	Email        string     `json:"email" validate:"required,email"`
	PasswordHash string     `json:"passwordHash,omitempty" validate:"omitempty"`
	Role         UserRole   `json:"role" validate:"required"`
	IsActive     bool       `json:"isActive"`
	LastLoginAt  *time.Time `json:"lastLoginAt,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    *time.Time `json:"updatedAt,omitempty"`
}

type CreateUserInput struct {
	FirstName string   `json:"firstName" validate:"required"`
	LastName  string   `json:"lastName" validate:"required"`
	Email     string   `json:"email" validate:"required,email"`
	Password  string   `json:"password" validate:"required,min=8"`
	Role      UserRole `json:"role" validate:"required"`
}

type UpdateUserInput struct {
	FirstName *string   `json:"firstName,omitempty" validate:"omitempty"`
	LastName  *string   `json:"lastName,omitempty" validate:"omitempty"`
	Email     *string   `json:"email,omitempty" validate:"omitempty,email"`
	Role      *UserRole `json:"role,omitempty" validate:"omitempty"`
	IsActive  *bool     `json:"isActive,omitempty" validate:"omitempty"`
}

type UserRepository interface {
	GetUser(ctx context.Context, id string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	ListUsers(ctx context.Context) ([]*User, error)
	CreateUser(ctx context.Context, user *User) (*User, error)
	UpdateUser(ctx context.Context, user *User) error
	UpdateUserPassword(ctx context.Context, id, passwordHash string) error
	UpdateUserLastLogin(ctx context.Context, id string) error
	DeleteUser(ctx context.Context, id string) error
	CheckBlacklistToken(ctx context.Context, kind, jti string) error
}

type UserService interface {
	GetUser(ctx context.Context, id string) (*User, error)
	ListUsers(ctx context.Context) ([]*User, error)
	CreateUser(ctx context.Context, input CreateUserInput) (*User, error)
	UpdateUser(ctx context.Context, id string, input UpdateUserInput) (*User, error)
	DeleteUser(ctx context.Context, id string) error
}
