package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/untrik/Avito-tech-internship/internal/models"
	"github.com/untrik/Avito-tech-internship/internal/repository"
	"github.com/untrik/Avito-tech-internship/internal/repository/postgres/transaction"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}
func (r *UserRepo) SetIsActive(ctx context.Context, userID string, isActive bool) (models.User, error) {
	const op = "repository.postgres.UserRepo.SetIsActive"

	const query = `
        UPDATE users
        SET is_active = $1
        WHERE user_id = $2
        RETURNING
            user_id,
            username,
            team_name,
            is_active
    `

	var (
		row *sql.Row
	)

	if tx, ok := transaction.TxFromCtx(ctx); ok {
		row = tx.QueryRowContext(ctx, query, isActive, userID)
	} else {
		row = r.db.QueryRowContext(ctx, query, isActive, userID)
	}

	var user models.User

	if err := row.Scan(
		&user.UserID,
		&user.Username,
		&user.TeamName,
		&user.IsActive,
	); err != nil {
		if err == sql.ErrNoRows {
			return models.User{}, repository.ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}
func (r *UserRepo) GetByID(ctx context.Context, userID string) (models.User, error) {
	const op = "repository.postgres.UserRepo.GetByID"

	const query = `
        SELECT
            user_id,
            username,
            team_name,
            is_active
        FROM users
        WHERE user_id = $1
    `

	var (
		row *sql.Row
	)

	if tx, ok := transaction.TxFromCtx(ctx); ok {
		row = tx.QueryRowContext(ctx, query, userID)
	} else {
		row = r.db.QueryRowContext(ctx, query, userID)
	}

	var user models.User

	err := row.Scan(
		&user.UserID,
		&user.Username,
		&user.TeamName,
		&user.IsActive,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.User{}, repository.ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}
func (r *UserRepo) GetReviews(ctx context.Context, userID string) ([]models.PullRequestShort, error) {
	const op = "repository.postgres.UserRepo.GetReviews"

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
		rows, err = tx.QueryContext(ctx, query, userID)
	} else {
		rows, err = r.db.QueryContext(ctx, query, userID)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var res []models.PullRequestShort

	for rows.Next() {
		var (
			pr        models.PullRequestShort
			statusStr string
		)

		if err := rows.Scan(
			&pr.PullRequestID,
			&pr.PullRequestName,
			&pr.AuthorID,
			&statusStr,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		pr.Status = models.PullRequestShortStatus(statusStr)
		res = append(res, pr)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return res, nil
}
func (r *UserRepo) Upsert(ctx context.Context, user models.User) (models.User, error) {
	const op = "repository.postgres.UserRepo.Upsert"

	const query = `
        INSERT INTO users (
            user_id,
            username,
            team_name,
            is_active
        )
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (user_id) DO UPDATE
        SET
            username  = EXCLUDED.username,
            team_name = EXCLUDED.team_name,
            is_active = EXCLUDED.is_active
        RETURNING
            user_id,
            username,
            team_name,
            is_active
    `

	var row *sql.Row
	if tx, ok := transaction.TxFromCtx(ctx); ok {
		row = tx.QueryRowContext(ctx, query,
			user.UserID,
			user.Username,
			user.TeamName,
			user.IsActive,
		)
	} else {
		row = r.db.QueryRowContext(ctx, query,
			user.UserID,
			user.Username,
			user.TeamName,
			user.IsActive,
		)
	}

	var updated models.User
	if err := row.Scan(
		&updated.UserID,
		&updated.Username,
		&updated.TeamName,
		&updated.IsActive,
	); err != nil {
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return updated, nil
}
