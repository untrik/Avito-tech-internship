package repository

import (
	"context"

	"github.com/untrik/Avito-tech-internship/internal/models"
)

type TeamRepository interface {
	AddTeam(ctx context.Context, team models.Team) (models.Team, error)
	GetTeam(ctx context.Context, teamName string) (models.Team, error)
}
