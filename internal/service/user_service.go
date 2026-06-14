package service

import (
	"context"
	"errors"
	"time"

	"user-age-api/db/sqlc"
	"user-age-api/internal/models"
	"user-age-api/internal/repository"
)

var ErrUserNotFound = repository.ErrUserNotFound

type UserInput struct {
	Name string
	DOB  time.Time
}

type UserService interface {
	CreateUser(ctx context.Context, input UserInput) (models.UserResponse, error)
	GetUser(ctx context.Context, id int32) (models.UserWithAgeResponse, error)
	ListUsers(ctx context.Context, limit int32, offset int32) ([]models.UserWithAgeResponse, error)
	UpdateUser(ctx context.Context, id int32, input UserInput) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(ctx context.Context, input UserInput) (models.UserResponse, error) {
	user, err := s.repo.Create(ctx, input.Name, input.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}
	return toUserResponse(user), nil
}

func (s *userService) GetUser(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserWithAgeResponse{}, err
	}
	return toUserWithAgeResponse(user), nil
}

func (s *userService) ListUsers(ctx context.Context, limit int32, offset int32) ([]models.UserWithAgeResponse, error) {
	users, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	responses := make([]models.UserWithAgeResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, toUserWithAgeResponse(user))
	}
	return responses, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, input UserInput) (models.UserResponse, error) {
	user, err := s.repo.Update(ctx, id, input.Name, input.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}
	return toUserResponse(user), nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.Delete(ctx, id)
}

func IsNotFound(err error) bool {
	return errors.Is(err, ErrUserNotFound)
}

func toUserResponse(user sqlc.User) models.UserResponse {
	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format(models.DateLayout),
	}
}

func toUserWithAgeResponse(user sqlc.User) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format(models.DateLayout),
		Age:  CalculateAge(user.Dob.Time, time.Now().UTC()),
	}
}