package service_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"

	testifymock "github.com/stretchr/testify/mock"

	"github.com/mohammad_ariqat/go-rest-api/internal/mocks"
	"github.com/mohammad_ariqat/go-rest-api/internal/model"
	"github.com/mohammad_ariqat/go-rest-api/internal/service"
	"github.com/stretchr/testify/assert"
)

func hashPassword(t *testing.T, plain string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}
	return string(h)
}

var ctx = context.Background()

func TestRegister_Success(t *testing.T) {

	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	req := model.CreateUserRequest{
		Name:     "mohammad",
		Email:    "mohammad@example.com",
		Password: "secret123",
	}

	mockDAO.On("Create", ctx, testifymock.AnythingOfType("*model.User")).Return(nil)

	user, err := svc.Register(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "mohammad", user.Name)
	assert.Equal(t, "user", user.Role)
	assert.NotEqual(t, "secret123", user.Password, "password should be hashed")
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("secret123")))
}

func TestRegister_WithAdminRole(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	mockDAO.On("Create", ctx, testifymock.AnythingOfType("*model.User")).Return(nil)

	user, err := svc.Register(ctx, model.CreateUserRequest{
		Name:     "basil",
		Email:    "basil@example.com",
		Password: "password",
		Role:     "admin",
	})

	assert.NoError(t, err)
	assert.Equal(t, "admin", user.Role)
}

func TestRegister_DAOError(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	mockDAO.On("Create", ctx, testifymock.AnythingOfType("*model.User")).Return(errors.New("duplicate entry"))

	user, err := svc.Register(ctx, model.CreateUserRequest{
		Name: "testuser", Email: "testuser@example.com", Password: "pass123",
	})

	assert.Nil(t, user)
	assert.EqualError(t, err, "duplicate entry")
}

func TestLogin_Success(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	storedHash := hashPassword(t, "secret123")

	mockDAO.On("GetByEmail", ctx, "mohammad@example.com").Return(&model.User{
		ID:       1,
		Email:    "mohammad@example.com",
		Password: storedHash,
		Role:     "user",
	}, nil)

	token, err := svc.Login(ctx, model.LoginRequest{
		Email:    "mohammad@example.com",
		Password: "secret123",
	})

	assert.NoError(t, err)
	assert.Contains(t, token, ".")
	assert.NotEmpty(t, token)
}

func TestLogin_WrongPassword(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	storedHash := hashPassword(t, "secret123")

	mockDAO.On("GetByEmail", ctx, "mohammad@example.com").Return(&model.User{
		ID:       1,
		Email:    "mohammad@example.com",
		Password: storedHash,
		Role:     "user",
	}, nil)

	token, err := svc.Login(ctx, model.LoginRequest{
		Email:    "mohammad@example.com",
		Password: "wrongpassword",
	})

	assert.Empty(t, token)
	assert.EqualError(t, err, "invalid credentials")
}

func TestLogin_UserNotFound(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	mockDAO.On("GetByEmail", ctx, "whoareyou@example.com").Return((*model.User)(nil), sql.ErrNoRows)

	token, err := svc.Login(ctx, model.LoginRequest{
		Email:    "whoareyou@example.com",
		Password: "anything",
	})

	assert.Empty(t, token)
	assert.EqualError(t, err, "invalid credentials")
}
func TestGetMe_Success(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	expected := &model.User{ID: 5, Name: "testuser2", Email: "testuser2@example.com", Role: "user"}

	mockDAO.On("GetByID", ctx, int64(5)).Return(expected, nil)

	user, err := svc.GetMe(ctx, 5)

	assert.NoError(t, err)
	assert.Equal(t, expected, user)
}

func TestGetMe_NotFound(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	mockDAO.On("GetByID", ctx, int64(99)).Return((*model.User)(nil), sql.ErrNoRows)

	user, err := svc.GetMe(ctx, 99)

	assert.Nil(t, user)
	assert.Error(t, err)
}
func TestGetUserByID_SelfAccess(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	expected := &model.User{ID: 3, Name: "testuser", Role: "user"}
	mockDAO.On("GetByID", ctx, int64(3)).Return(expected, nil)

	user, err := svc.GetUserByID(ctx, 3, "user", 3)

	assert.NoError(t, err)
	assert.Equal(t, expected, user)
}

func TestGetUserByID_AdminAccess(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	expected := &model.User{ID: 7, Name: "testuser", Role: "user"}
	mockDAO.On("GetByID", ctx, int64(7)).Return(expected, nil)

	user, err := svc.GetUserByID(ctx, 1, "admin", 7)

	assert.NoError(t, err)
	assert.Equal(t, expected, user)
}

func TestGetUserByID_Forbidden(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	user, err := svc.GetUserByID(ctx, 1, "user", 99)

	assert.Nil(t, user)
	assert.EqualError(t, err, "unauthorized")
}

func TestGetAllUsers_AdminSuccess(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	expected := []model.User{
		{ID: 1, Name: "mohammad"},
		{ID: 2, Name: "basil"},
	}
	mockDAO.On("GetAll", ctx).Return(expected, nil)

	users, err := svc.GetAllUsers(ctx, "admin")

	assert.NoError(t, err)
	assert.Len(t, users, 2)
	assert.Equal(t, expected, users)
}
func TestGetAllUsers_NonAdminForbidden(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	users, err := svc.GetAllUsers(ctx, "user")

	assert.Nil(t, users)
	assert.EqualError(t, err, "unauthorized")
}

func TestGetAllUsers_DAOError(t *testing.T) {
	mockDAO := mocks.NewUserDAO(t)
	svc := service.NewUserService(mockDAO)

	mockDAO.On("GetAll", ctx).Return([]model.User(nil), errors.New("db connection lost"))

	users, err := svc.GetAllUsers(ctx, "admin")

	assert.Nil(t, users)
	assert.EqualError(t, err, "db connection lost")
}
