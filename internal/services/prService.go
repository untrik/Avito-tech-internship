package services

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/untrik/Avito-tech-internship/internal/models"
	"github.com/untrik/Avito-tech-internship/internal/repository"
)

// type PullRequestServiceInterface interface {
// 	Create(ctx context.Context, pullRequestID, pulPullRequestName, authorID string) (models.PullRequest, error)
// 	ReassignReviewer(ctx context.Context, pullRequestID, oldReviewerID string) (models.PullRequest, error)
// 	Merge(ctx context.Context, pullRequestID string) (models.PullRequest, error)
// }

type PullRequestService struct {
	pullRequestRepo repository.PullRequestRepository
	userRepo        repository.UserRepository
	teamRepo        repository.TeamRepository
}

func NewPullRequestService(
	prRepo repository.PullRequestRepository,
	userRepo repository.UserRepository,
	teamRepo repository.TeamRepository,
) *PullRequestService {
	return &PullRequestService{
		pullRequestRepo: prRepo,
		userRepo:        userRepo,
		teamRepo:        teamRepo,
	}
}
func (s *PullRequestService) Create(ctx context.Context, pullRequestID, pullRequestName, authorID string) (models.PullRequest, error) {
	const op = "services.prService.Create"
	if strings.TrimSpace(pullRequestID) == "" {
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, models.ValidationError("pull_request_id is empty"))
	}
	if strings.TrimSpace(authorID) == "" {
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, models.ValidationError("author_id is empty"))
	}
	if strings.TrimSpace(pullRequestName) == "" {
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, models.ValidationError("pull_request_name is empty"))
	}
	exclude := map[string]struct{}{authorID: {}}
	reviewers, err := s.pickReviewers(ctx, authorID, 2, exclude)
	if err != nil {
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
	}
	now := time.Now().UTC()
	pullRequest := models.PullRequest{
		PullRequestID:     pullRequestID,
		PullRequestName:   pullRequestName,
		AuthorID:          authorID,
		Status:            models.PullRequestStatusOPEN,
		AssignedReviewers: reviewers,
		CreatedAt:         &now,
	}
	createdPullRequest, err := s.pullRequestRepo.Create(ctx, pullRequest)
	if err != nil {
		if errors.Is(err, repository.ErrPullRequestAlreadyExists) {
			return models.PullRequest{}, fmt.Errorf("%s: %w", op, models.AlreadyExistsError("pull_request"))
		}
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
	}
	return createdPullRequest, nil
}
func (s *PullRequestService) Merge(ctx context.Context, pullRequestID string) (models.PullRequest, error) {
	const op = "services.prService.Merge"
	if strings.TrimSpace(pullRequestID) == "" {
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, models.ValidationError("pull_request_id is empty"))
	}
	pullRequest, err := s.GetByID(ctx, pullRequestID)
	if err != nil {
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
	}
	if pullRequest.Status == models.PullRequestStatusMERGED {
		return pullRequest, nil
	}
	now := time.Now().UTC()
	pullRequest.Status = models.PullRequestStatusMERGED
	pullRequest.MergedAt = &now
	pullRequestMerged, err := s.pullRequestRepo.Update(ctx, pullRequest)
	if err != nil {
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
	}
	return pullRequestMerged, nil
}
func (s *PullRequestService) GetByID(ctx context.Context, pullRequestID string) (models.PullRequest, error) {
	const op = "services.prService.GetByID"
	pullRequest, err := s.pullRequestRepo.GetByID(ctx, pullRequestID)
	if err != nil {
		if errors.Is(err, repository.ErrPullRequestNotFound) {
			return models.PullRequest{}, fmt.Errorf("%s: %w", op, models.NotFoundError("pull_request"))
		}
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
	}
	return pullRequest, nil
}
func (s *PullRequestService) pickReviewers(ctx context.Context, teamUserID string, limit int, exclude map[string]struct{}) ([]string, error) {
	const op = "services.prService.pickReviewers"
	author, err := s.userRepo.GetByID(ctx, teamUserID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, models.NotFoundError("user"))
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	team, err := s.teamRepo.GetTeam(ctx, author.TeamName)
	if err != nil {
		if errors.Is(err, repository.ErrTeamNotFound) {
			return nil, fmt.Errorf("%s: %w", op, models.NotFoundError("team"))
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	candidates := []string{}
	for _, v := range team.Members {
		if !v.IsActive {
			continue
		}
		if _, skip := exclude[v.UserID]; skip {
			continue
		}
		candidates = append(candidates, v.UserID)
	}

	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}
	return candidates, nil
}

func (s *PullRequestService) ReassignReviewer(ctx context.Context, pullRequestID, oldReviewerID string) (models.ReassignResult, error) {
	const op = "services.prService.ReassignReviewer"
	if strings.TrimSpace(pullRequestID) == "" {
		return models.ReassignResult{}, fmt.Errorf("%s: %w", op, models.ValidationError("pull_request_id is empty"))
	}
	if strings.TrimSpace(oldReviewerID) == "" {
		return models.ReassignResult{}, fmt.Errorf("%s: %w", op, models.ValidationError("old_reviewer_id is empty"))
	}
	pullRequest, err := s.pullRequestRepo.GetByID(ctx, pullRequestID)
	if err != nil {
		if errors.Is(err, repository.ErrPullRequestNotFound) {
			return models.ReassignResult{}, fmt.Errorf("%s: %w", op, models.NotFoundError("pull_request"))
		}
		return models.ReassignResult{}, fmt.Errorf("%s: %w", op, err)
	}
	if pullRequest.Status == models.PullRequestStatusMERGED {
		return models.ReassignResult{}, fmt.Errorf("%s: %w", op, models.MergedStatusError())
	}
	exclude := map[string]struct{}{oldReviewerID: {}}
	idx := -1
	for i, v := range pullRequest.AssignedReviewers {
		if v == oldReviewerID {
			idx = i
			continue
		}
		exclude[v] = struct{}{}
	}
	if idx == -1 {
		return models.ReassignResult{}, fmt.Errorf("%s: %w", op, models.NotAssignedError())
	}

	newReviewer, err := s.pickReviewers(ctx, oldReviewerID, 1, exclude)
	if err != nil {
		return models.ReassignResult{}, fmt.Errorf("%s: %w", op, err)
	}
	if len(newReviewer) == 0 {
		return models.ReassignResult{}, fmt.Errorf("%s: %w", op, models.NoCandidateError())
	}
	pullRequest.AssignedReviewers[idx] = newReviewer[0]
	updatedPullRequest, err := s.pullRequestRepo.Update(ctx, pullRequest)
	if err != nil {
		return models.ReassignResult{}, fmt.Errorf("%s: %w", op, err)
	}
	return models.ReassignResult{
		PullRequest: updatedPullRequest,
		ReplacedBy:  newReviewer[0],
	}, nil
}
