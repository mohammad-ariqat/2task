package service

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"

	"github.com/mohammad_ariqat/go-rest-api/internal/dao"
	"github.com/mohammad_ariqat/go-rest-api/internal/model"
)

type UserService interface {
	Register(ctx context.Context, req model.CreateUserRequest) (*model.User, error)
	Login(ctx context.Context, req model.LoginRequest) (string, error)
	GetMe(ctx context.Context, id int64) (*model.User, error)
	GetUserByID(ctx context.Context, requesterID int64, requesterRole string, targetID int64) (*model.User, error)
	GetAllUsers(ctx context.Context, requesterRole string) ([]model.User, error)
}

type userService struct {
	dao dao.UserDAO
}

func NewUserService(d dao.UserDAO) UserService {
	return &userService{dao: d}
}

func (s *userService) Register(ctx context.Context, req model.CreateUserRequest) (*model.User, error) {

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	role := req.Role
	if role == "" {
		role = "user"
	}

	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashed),
		Role:     role,
	}

	if err := s.dao.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userService) Login(ctx context.Context, req model.LoginRequest) (string, error) {
	user, err := s.dao.GetByEmail(ctx, req.Email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	return GenerateToken(user.ID, user.Role)
}

func (s *userService) GetMe(ctx context.Context, id int64) (*model.User, error) {
	return s.dao.GetByID(ctx, id)
}

func (s *userService) GetUserByID(ctx context.Context, requesterID int64, requesterRole string, targetID int64) (*model.User, error) {
	if requesterRole != "admin" && requesterID != targetID {
		return nil, errors.New("unauthorized")
	}
	return s.dao.GetByID(ctx, targetID)
}

func (s *userService) GetAllUsers(ctx context.Context, requesterRole string) ([]model.User, error) {
	if requesterRole != "admin" {
		return nil, errors.New("unauthorized")
	}
	return s.dao.GetAll(ctx)
}
