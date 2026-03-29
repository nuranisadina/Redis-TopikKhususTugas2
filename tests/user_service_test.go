package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/redis-method-tracker/internal/models"
	"github.com/redis-method-tracker/internal/services"
)

// --- Mock Repository ---

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetAll(ctx context.Context) ([]*models.User, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.User), args.Error(1)
}

func (m *MockUserRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// --- Tests ---

func TestCreateUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := services.NewUserService(mockRepo)

	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)

	req := &models.CreateUserRequest{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	user, err := svc.CreateUser(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "John Doe", user.Name)
	assert.Equal(t, "john@example.com", user.Email)
	assert.NotEmpty(t, user.ID)
	assert.WithinDuration(t, time.Now().UTC(), user.CreatedAt, 2*time.Second)
	mockRepo.AssertExpectations(t)
}

func TestCreateUser_ValidationError_EmptyName(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := services.NewUserService(mockRepo)

	req := &models.CreateUserRequest{
		Name:  "",
		Email: "john@example.com",
	}

	user, err := svc.CreateUser(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "name is required")
}

func TestCreateUser_ValidationError_InvalidEmail(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := services.NewUserService(mockRepo)

	req := &models.CreateUserRequest{
		Name:  "John Doe",
		Email: "invalid-email",
	}

	user, err := svc.CreateUser(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "invalid email format")
}

func TestCreateUser_RepositoryError(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := services.NewUserService(mockRepo)

	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).
		Return(errors.New("redis connection error"))

	req := &models.CreateUserRequest{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	user, err := svc.CreateUser(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "redis connection error")
	mockRepo.AssertExpectations(t)
}

func TestGetUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := services.NewUserService(mockRepo)

	expected := &models.User{
		ID:        "test-id",
		Name:      "John Doe",
		Email:     "john@example.com",
		CreatedAt: time.Now().UTC(),
	}

	mockRepo.On("GetByID", mock.Anything, "test-id").Return(expected, nil)

	user, err := svc.GetUser(context.Background(), "test-id")

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, expected.ID, user.ID)
	assert.Equal(t, expected.Name, user.Name)
	mockRepo.AssertExpectations(t)
}

func TestGetUser_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := services.NewUserService(mockRepo)

	mockRepo.On("GetByID", mock.Anything, "nonexistent").Return(nil, nil)

	user, err := svc.GetUser(context.Background(), "nonexistent")

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "user not found")
	mockRepo.AssertExpectations(t)
}

func TestGetAllUsers_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := services.NewUserService(mockRepo)

	expected := []*models.User{
		{ID: "1", Name: "Alice", Email: "alice@example.com"},
		{ID: "2", Name: "Bob", Email: "bob@example.com"},
	}

	mockRepo.On("GetAll", mock.Anything).Return(expected, nil)

	users, err := svc.GetAllUsers(context.Background())

	assert.NoError(t, err)
	assert.Len(t, users, 2)
	mockRepo.AssertExpectations(t)
}

func TestDeleteUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := services.NewUserService(mockRepo)

	mockRepo.On("Delete", mock.Anything, "test-id").Return(nil)

	err := svc.DeleteUser(context.Background(), "test-id")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeleteUser_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	svc := services.NewUserService(mockRepo)

	mockRepo.On("Delete", mock.Anything, "nonexistent").Return(errors.New("user not found"))

	err := svc.DeleteUser(context.Background(), "nonexistent")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user not found")
	mockRepo.AssertExpectations(t)
}
