package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/untrik/Avito-tech-internship/internal/models"
	"github.com/untrik/Avito-tech-internship/internal/repository"
)

// type UserServiceInterface interface {
// 	SetIsActive(ctx context.Context, userID string, isActive bool) (models.User, error)
// 	GetReview(ctx context.Context, userID string) ([]models.PullRequest, error)
// }

type UserService struct {
	userRepo repository.UserRepository
}

func NewUserService(
	userRepo repository.UserRepository,
) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}
func (s *UserService) GetUser(ctx context.Context, userID string) (models.User, error) {
	const op = "services.userService.GetUser"
	if strings.TrimSpace(userID) == "" {
		return models.User{}, fmt.Errorf("%s: %w", op, models.ValidationError("user_id is empty"))
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return models.User{}, fmt.Errorf("%s: %w", op, models.NotFoundError("user"))
		}
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}
	return user, nil
}
func (s *UserService) SetIsActive(ctx context.Context, userID string, isActive bool) (models.User, error) {
	const op = "services.userService.SetIsActive"
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return models.User{}, err
	}
	if user.IsActive == isActive {
		return user, nil
	}
	updatedUser, err := s.userRepo.SetIsActive(ctx, user.UserID, isActive)
	if err != nil {
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return updatedUser, nil
}
func (s *UserService) GetReview(ctx context.Context, userID string) ([]models.PullRequestShort, error) {
	const op = "services.userService.GetReview"
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	pullRequests, err := s.userRepo.GetReviews(ctx, user.UserID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return pullRequests, nil
}
