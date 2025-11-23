package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"
	"github.com/untrik/Avito-tech-internship/internal/models"
	"github.com/untrik/Avito-tech-internship/internal/repository"
	"github.com/untrik/Avito-tech-internship/internal/repository/postgres/transaction"
)

type TeamRepo struct {
	db *sql.DB
}

func NewTeamRepo(db *sql.DB) *TeamRepo {
	return &TeamRepo{db: db}
}
func (r *TeamRepo) AddTeam(ctx context.Context, team models.Team) (models.Team, error) {
	const op = "repository.postgres.TeamRepo.AddTeam"

	const query = `
        INSERT INTO teams (
            team_name
        )
        VALUES ($1)
    `

	var (
		res sql.Result
		err error
	)

	if tx, ok := transaction.TxFromCtx(ctx); ok {
		res, err = tx.ExecContext(ctx, query, team.TeamName)
	} else {
		res, err = r.db.ExecContext(ctx, query, team.TeamName)
	}

	if err != nil {
		if pgErr, ok := err.(*pq.Error); ok && pgErr.Code == "23505" {
			return models.Team{}, repository.ErrTeamAlreadyExists
		}
		return models.Team{}, fmt.Errorf("%s: %w", op, err)
	}

	if rows, err := res.RowsAffected(); err == nil && rows == 0 {

		return models.Team{}, fmt.Errorf("%s: %w", op, err)
	}
	return team, nil

}
func (r *TeamRepo) GetTeam(ctx context.Context, teamName string) (models.Team, error) {
	const op = "repository.postgres.TeamRepo.GetTeam"

	const teamQuery = `
        SELECT
            team_name
        FROM teams
        WHERE team_name = $1
    `

	const membersQuery = `
        SELECT
            user_id,
            username,
            is_active
        FROM users
        WHERE team_name = $1
        ORDER BY user_id
    `

	var (
		team models.Team
		row  *sql.Row
	)

	if tx, ok := transaction.TxFromCtx(ctx); ok {
		row = tx.QueryRowContext(ctx, teamQuery, teamName)
	} else {
		row = r.db.QueryRowContext(ctx, teamQuery, teamName)
	}

	if err := row.Scan(&team.TeamName); err != nil {
		if err == sql.ErrNoRows {
			return models.Team{}, repository.ErrTeamNotFound
		}
		return models.Team{}, fmt.Errorf("%s: %w", op, err)
	}

	var (
		rows *sql.Rows
		err  error
	)

	if tx, ok := transaction.TxFromCtx(ctx); ok {
		rows, err = tx.QueryContext(ctx, membersQuery, teamName)
	} else {
		rows, err = r.db.QueryContext(ctx, membersQuery, teamName)
	}
	if err != nil {
		return models.Team{}, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	members := make([]models.TeamMember, 0)

	for rows.Next() {
		var m models.TeamMember
		if err := rows.Scan(
			&m.UserID,
			&m.Username,
			&m.IsActive,
		); err != nil {
			return models.Team{}, fmt.Errorf("%s: %w", op, err)
		}
		members = append(members, m)
	}

	if err := rows.Err(); err != nil {
		return models.Team{}, fmt.Errorf("%s: %w", op, err)
	}

	team.Members = members
	return team, nil
}
