package repository

import (
	"context"

	"github.com/untrik/Avito-tech-internship/internal/models"
)

type UserRepository interface {
	SetIsActive(ctx context.Context, userID string, isActive bool) (models.User, error)
	GetByID(ctx context.Context, userID string) (models.User, error)
	GetReviews(ctx context.Context, userID string) ([]models.PullRequestShort, error)
	Upsert(ctx context.Context, user models.User) (models.User, error)
}
