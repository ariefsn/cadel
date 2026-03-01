package models

import (
	"context"
	"errors"
	"testing"

	userpkg "github.com/ariefsn/cadel/internal/user"
	"github.com/ariefsn/cadel/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// GetUser tests

func TestUserService_GetUser_Success(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()
	userID := "user-id-1"
	expected := &models.User{ID: userID, Email: "user@example.com", Role: models.UserRoleUser}

	repo.EXPECT().GetUser(mock.Anything, userID).Return(expected, nil).Once()

	result, err := svc.GetUser(ctx, userID)

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestUserService_GetUser_NotFound(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()

	repo.EXPECT().GetUser(mock.Anything, "nonexistent").Return(nil, errors.New("user not found")).Once()

	result, err := svc.GetUser(ctx, "nonexistent")

	assert.Error(t, err)
	assert.Nil(t, result)
}

// ListUsers tests

func TestUserService_ListUsers_Success(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()
	expected := []*models.User{
		{ID: "user-1", Email: "a@example.com", Role: models.UserRoleUser},
		{ID: "user-2", Email: "b@example.com", Role: models.UserRoleAdmin},
	}

	repo.EXPECT().ListUsers(mock.Anything).Return(expected, nil).Once()

	result, err := svc.ListUsers(ctx)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestUserService_ListUsers_Empty(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()

	repo.EXPECT().ListUsers(mock.Anything).Return([]*models.User{}, nil).Once()

	result, err := svc.ListUsers(ctx)

	assert.NoError(t, err)
	assert.Empty(t, result)
}

// CreateUser tests

func TestUserService_CreateUser_Success(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()
	input := models.CreateUserInput{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john@example.com",
		Password:  "securepassword",
		Role:      models.UserRoleUser,
	}
	created := &models.User{
		ID:        "new-user-id",
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Email:     input.Email,
		Role:      input.Role,
		IsActive:  true,
	}

	repo.EXPECT().CreateUser(mock.Anything, mock.MatchedBy(func(u *models.User) bool {
		return u.Email == input.Email &&
			u.FirstName == input.FirstName &&
			u.LastName == input.LastName &&
			u.Role == input.Role &&
			u.IsActive &&
			u.PasswordHash != "" &&
			u.PasswordHash != input.Password // password must be hashed
	})).Return(created, nil).Once()

	result, err := svc.CreateUser(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "new-user-id", result.ID)
}

func TestUserService_CreateUser_RepoError(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()
	input := models.CreateUserInput{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "securepassword",
		Role:      models.UserRoleUser,
	}

	repo.EXPECT().CreateUser(mock.Anything, mock.Anything).Return(nil, errors.New("email already exists")).Once()

	result, err := svc.CreateUser(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// UpdateUser tests

func TestUserService_UpdateUser_Success(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()
	userID := "user-id-1"
	existing := &models.User{
		ID:        userID,
		FirstName: "Old",
		LastName:  "Name",
		Email:     "old@example.com",
		Role:      models.UserRoleUser,
		IsActive:  true,
	}

	newFirst := "New"
	newEmail := "new@example.com"
	input := models.UpdateUserInput{
		FirstName: &newFirst,
		Email:     &newEmail,
	}

	repo.EXPECT().GetUser(mock.Anything, userID).Return(existing, nil).Once()
	repo.EXPECT().UpdateUser(mock.Anything, mock.MatchedBy(func(u *models.User) bool {
		return u.ID == userID && u.FirstName == newFirst && u.Email == newEmail
	})).Return(nil).Once()

	result, err := svc.UpdateUser(ctx, userID, input)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, newFirst, result.FirstName)
	assert.Equal(t, newEmail, result.Email)
}

func TestUserService_UpdateUser_NotFound(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()

	repo.EXPECT().GetUser(mock.Anything, "nonexistent").Return(nil, errors.New("user not found")).Once()

	result, err := svc.UpdateUser(ctx, "nonexistent", models.UpdateUserInput{})

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestUserService_UpdateUser_AllFields(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()
	userID := "user-id-1"
	existing := &models.User{
		ID:        userID,
		FirstName: "Old",
		LastName:  "Name",
		Email:     "old@example.com",
		Role:      models.UserRoleUser,
		IsActive:  true,
	}

	newFirst := "Updated"
	newLast := "User"
	newEmail := "updated@example.com"
	newRole := models.UserRoleAdmin
	isActive := false
	input := models.UpdateUserInput{
		FirstName: &newFirst,
		LastName:  &newLast,
		Email:     &newEmail,
		Role:      &newRole,
		IsActive:  &isActive,
	}

	repo.EXPECT().GetUser(mock.Anything, userID).Return(existing, nil).Once()
	repo.EXPECT().UpdateUser(mock.Anything, mock.Anything).Return(nil).Once()

	result, err := svc.UpdateUser(ctx, userID, input)

	assert.NoError(t, err)
	assert.Equal(t, newFirst, result.FirstName)
	assert.Equal(t, newLast, result.LastName)
	assert.Equal(t, newEmail, result.Email)
	assert.Equal(t, newRole, result.Role)
	assert.False(t, result.IsActive)
}

// DeleteUser tests

func TestUserService_DeleteUser_Success(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()
	userID := "user-id-1"
	existing := &models.User{ID: userID, Email: "user@example.com", Role: models.UserRoleUser}

	repo.EXPECT().GetUser(mock.Anything, userID).Return(existing, nil).Once()
	repo.EXPECT().DeleteUser(mock.Anything, userID).Return(nil).Once()

	err := svc.DeleteUser(ctx, userID)

	assert.NoError(t, err)
}

func TestUserService_DeleteUser_NotFound(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()

	repo.EXPECT().GetUser(mock.Anything, "nonexistent").Return(nil, errors.New("user not found")).Once()

	err := svc.DeleteUser(ctx, "nonexistent")

	assert.Error(t, err)
}

func TestUserService_DeleteUser_RepoError(t *testing.T) {
	repo := NewUserRepositoryMock(t)
	svc := userpkg.NewUserService(repo)

	ctx := context.Background()
	userID := "user-id-1"
	existing := &models.User{ID: userID, Email: "user@example.com", Role: models.UserRoleUser}

	repo.EXPECT().GetUser(mock.Anything, userID).Return(existing, nil).Once()
	repo.EXPECT().DeleteUser(mock.Anything, userID).Return(errors.New("db error")).Once()

	err := svc.DeleteUser(ctx, userID)

	assert.Error(t, err)
}

