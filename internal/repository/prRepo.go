package repository

import (
	"context"

	"github.com/untrik/Avito-tech-internship/internal/models"
)

type PullRequestRepository interface {
	Create(ctx context.Context, pullRequest models.PullRequest) (models.PullRequest, error)
	GetByID(ctx context.Context, pullRequestID string) (models.PullRequest, error)
	Update(ctx context.Context, pullRequest models.PullRequest) (models.PullRequest, error)
	ListByReviewer(ctx context.Context, reviewerID string) ([]models.PullRequestShort, error)
}
