package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/lib/pq"
	"github.com/untrik/Avito-tech-internship/internal/models"
	"github.com/untrik/Avito-tech-internship/internal/repository"
	"github.com/untrik/Avito-tech-internship/internal/repository/postgres/transaction"
)

type PullRequestRepo struct {
	db *sql.DB
}

func NewPullRequestRepo(db *sql.DB) *PullRequestRepo {
	return &PullRequestRepo{db: db}
}
func (r *PullRequestRepo) Create(ctx context.Context, pullRequest models.PullRequest) (models.PullRequest, error) {
	const op = "repository.postgres.PullRequestRepo.Create"
	const query = `
        INSERT INTO pull_requests (
            pull_request_id,
            pull_request_name,
            author_id,
            status,
            assigned_reviewers,
            created_at,
            merged_at
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7)`
	reviewersJSON, err := json.Marshal(pullRequest.AssignedReviewers)
	if err != nil {
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
	}

	if tx, ok := transaction.TxFromCtx(ctx); ok {
		_, err = tx.ExecContext(
			ctx,
			query,
			pullRequest.PullRequestID,
			pullRequest.PullRequestName,
			pullRequest.AuthorID,
			pullRequest.Status,
			reviewersJSON,
			pullRequest.CreatedAt,
			pullRequest.MergedAt,
		)
	} else {
		_, err = r.db.ExecContext(
			ctx,
			query,
			pullRequest.PullRequestID,
			pullRequest.PullRequestName,
			pullRequest.AuthorID,
			pullRequest.Status,
			reviewersJSON,
			pullRequest.CreatedAt,
			pullRequest.MergedAt,
		)
	}
	if err != nil {
		if pgErr, ok := err.(*pq.Error); ok && pgErr.Code == "23505" {
			return models.PullRequest{}, repository.ErrPullRequestAlreadyExists
		}
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
	}
	return pullRequest, nil
}

func (r *PullRequestRepo) GetByID(ctx context.Context, pullRequestID string) (models.PullRequest, error) {
	const op = "repository.postgres.PullRequestRepo.GetByID"

	const query = `
        SELECT
            pull_request_id,
            pull_request_name,
            author_id,
            status,
            assigned_reviewers,
            created_at,
            merged_at
        FROM pull_requests
        WHERE pull_request_id = $1
    `
	var row *sql.Row
	if tx, ok := transaction.TxFromCtx(ctx); ok {
		row = tx.QueryRowContext(ctx, query, pullRequestID)
	} else {
		row = r.db.QueryRowContext(ctx, query, pullRequestID)
	}
	var (
		pullRequest   models.PullRequest
		reviewersJSON []byte
	)

	err := row.Scan(
		&pullRequest.PullRequestID,
		&pullRequest.PullRequestName,
		&pullRequest.AuthorID,
		&pullRequest.Status,
		&reviewersJSON,
		&pullRequest.CreatedAt,
		&pullRequest.MergedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.PullRequest{}, repository.ErrPullRequestNotFound
		}
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
	}

	if len(reviewersJSON) > 0 {
		if err := json.Unmarshal(reviewersJSON, &pullRequest.AssignedReviewers); err != nil {
			return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
		}
	}

	return pullRequest, nil
}
func (r *PullRequestRepo) Update(ctx context.Context, pullRequest models.PullRequest) (models.PullRequest, error) {
	const op = "repository.postgres.PullRequestRepo.Update"

	const query = `
        UPDATE pull_requests
        SET
            status             = $1,
            assigned_reviewers = $2,
            merged_at          = $3
        WHERE pull_request_id = $4
    `

	reviewersJSON, err := json.Marshal(pullRequest.AssignedReviewers)
	if err != nil {
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
	}
	var res sql.Result
	if tx, ok := transaction.TxFromCtx(ctx); ok {
		res, err = tx.ExecContext(
			ctx,
			query,
			pullRequest.Status,
			reviewersJSON,
			pullRequest.MergedAt,
		)
	} else {
		res, err = r.db.ExecContext(
			ctx,
			query,
			pullRequest.Status,
			reviewersJSON,
			pullRequest.MergedAt,
		)
	}

	if err != nil {
		return models.PullRequest{}, fmt.Errorf("%s: %w", op, err)
	}

	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return models.PullRequest{}, repository.ErrPullRequestNotFound
	}

	return pullRequest, nil
}
func (r *PullRequestRepo) ListByReviewer(ctx context.Context, reviewerID string) ([]models.PullRequestShort, error) {
	const op = "repository.postgres.PullRequestRepo.ListByReviewer"

	const query = `
        SELECT
            pull_request_id,
            pull_request_name,
            author_id,
            status
        FROM pull_requests
        WHERE assigned_reviewers ? $1
        ORDER BY created_at DESC
    `
	var (
		rows *sql.Rows
		err  error
	)
	if tx, ok := transaction.TxFromCtx(ctx); ok {
		rows, err = tx.QueryContext(ctx, query, reviewerID)
	} else {
		rows, err = r.db.QueryContext(ctx, query, reviewerID)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var res []models.PullRequestShort

	for rows.Next() {
		var (
			pullRequest models.PullRequestShort
			statusStr   string
		)

		if err := rows.Scan(
			&pullRequest.PullRequestID,
			&pullRequest.PullRequestName,
			&pullRequest.AuthorID,
			&statusStr,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		pullRequest.Status = models.PullRequestShortStatus(statusStr)
		res = append(res, pullRequest)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return res, nil
}
