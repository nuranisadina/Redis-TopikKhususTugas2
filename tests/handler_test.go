package tests

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/redis-method-tracker/internal/handlers"
	"github.com/redis-method-tracker/internal/models"
)

// --- Mock Service ---

type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.User, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) GetUser(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) GetAllUsers(ctx context.Context) ([]*models.User, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.User), args.Error(1)
}

func (m *MockUserService) DeleteUser(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestCreateUserHandler_Success(t *testing.T) {
	mockService := new(MockUserService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	handler := handlers.NewUserHandler(mockService, logger)

	expectedUser := &models.User{
		ID:    "test-id",
		Name:  "John Doe",
		Email: "john@example.com",
	}

	mockService.On("CreateUser", mock.Anything, mock.AnythingOfType("*models.CreateUserRequest")).
		Return(expectedUser, nil)

	body := `{"name":"John Doe","email":"john@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.CreateUser(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)

	var resp models.APIResponse
	err := json.NewDecoder(rr.Body).Decode(&resp)
	assert.NoError(t, err)
	assert.True(t, resp.Success)
	mockService.AssertExpectations(t)
}

func TestCreateUserHandler_InvalidBody(t *testing.T) {
	mockService := new(MockUserService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	handler := handlers.NewUserHandler(mockService, logger)

	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.CreateUser(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetAllUsersHandler_Success(t *testing.T) {
	mockService := new(MockUserService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	handler := handlers.NewUserHandler(mockService, logger)

	users := []*models.User{
		{ID: "1", Name: "Alice", Email: "alice@example.com"},
	}
	mockService.On("GetAllUsers", mock.Anything).Return(users, nil)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rr := httptest.NewRecorder()

	handler.GetAllUsers(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp models.APIResponse
	err := json.NewDecoder(rr.Body).Decode(&resp)
	assert.NoError(t, err)
	assert.True(t, resp.Success)
	mockService.AssertExpectations(t)
}

func TestGetUserHandler_Success(t *testing.T) {
	mockService := new(MockUserService)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	handler := handlers.NewUserHandler(mockService, logger)

	expectedUser := &models.User{
		ID:    "test-id",
		Name:  "John Doe",
		Email: "john@example.com",
	}
	mockService.On("GetUser", mock.Anything, "test-id").Return(expectedUser, nil)

	r := chi.NewRouter()
	r.Get("/users/{id}", handler.GetUser)

	req := httptest.NewRequest(http.MethodGet, "/users/test-id", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp models.APIResponse
	err := json.NewDecoder(rr.Body).Decode(&resp)
	assert.NoError(t, err)
	assert.True(t, resp.Success)
	mockService.AssertExpectations(t)
}
