package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/untrik/Avito-tech-internship/internal/models"
	"github.com/untrik/Avito-tech-internship/internal/repository"
)

//	type TeamServiceInterface interface {
//		AddTeam(ctx context.Context, team models.Team) (models.Team, error)
//		GetTeam(ctx context.Context, teamName string) (models.Team, error)
//	}
type TeamService struct {
	teamRepo  repository.TeamRepository
	userRepo  repository.UserRepository
	txManager repository.TxManager
}

func NewTeamService(
	teamRepo repository.TeamRepository,
	userRepo repository.UserRepository,
	txManager repository.TxManager,
) *TeamService {
	return &TeamService{
		teamRepo:  teamRepo,
		userRepo:  userRepo,
		txManager: txManager,
	}
}
func (s *TeamService) AddTeam(ctx context.Context, team models.Team) (models.Team, error) {
	const op = "services.teamService.AddTeam"
	if strings.TrimSpace(team.TeamName) == "" {
		return models.Team{}, fmt.Errorf("%s: %w", op, models.ValidationError("team_name is empty"))
	}
	if len(team.Members) == 0 {
		return models.Team{}, fmt.Errorf("%s: %w", op, models.ValidationError("members is empty"))
	}
	seenMember := make(map[string]struct{})
	for i, v := range team.Members {
		if strings.TrimSpace(v.UserID) == "" {
			return models.Team{}, fmt.Errorf(
				"%s: %w",
				op,
				models.ValidationError(fmt.Sprintf("member[%d].user_id is empty", i)))
		}
		if strings.TrimSpace(v.Username) == "" {
			return models.Team{}, fmt.Errorf(
				"%s: %w",
				op,
				models.ValidationError(fmt.Sprintf("member[%d].username is empty", i)))
		}
		if _, ok := seenMember[v.UserID]; ok {
			return models.Team{}, fmt.Errorf(
				"%s: %w",
				op,
				models.ValidationError(fmt.Sprintf("duplicate user=%s", v.UserID)))
		}
		seenMember[v.UserID] = struct{}{}

	}
	var createdTeam models.Team
	err := s.txManager.WithTx(ctx, func(txCtx context.Context) error {
		teamTX, err := s.teamRepo.AddTeam(txCtx, team)
		if err != nil {
			if errors.Is(err, repository.ErrTeamAlreadyExists) {
				return fmt.Errorf("%s: %w", op, models.AlreadyExistsError("team"))
			}
			return fmt.Errorf("%s: %w", op, err)
		}
		for _, m := range team.Members {
			user := models.User{
				IsActive: m.IsActive,
				TeamName: team.TeamName,
				UserID:   m.UserID,
				Username: m.Username,
			}

			if _, err := s.userRepo.Upsert(txCtx, user); err != nil {
				return fmt.Errorf("%s: %w", op, err)
			}
		}
		createdTeam = teamTX
		return nil
	})
	if err != nil {
		return models.Team{}, fmt.Errorf("%s: %w", op, err)
	}
	return createdTeam, nil
}
func (s *TeamService) GetTeam(ctx context.Context, teamName string) (models.Team, error) {
	const op = "services.teamService.GetTeam"
	if strings.TrimSpace(teamName) == "" {
		return models.Team{}, fmt.Errorf("%s: %w", op, models.ValidationError("team_name is empty"))
	}
	team, err := s.teamRepo.GetTeam(ctx, teamName)
	if err != nil {
		if errors.Is(err, repository.ErrTeamNotFound) {
			return models.Team{}, fmt.Errorf("%s: %w", op, models.NotFoundError("team"))
		}
		return models.Team{}, fmt.Errorf("%s: %w", op, err)
	}
	return team, nil
}
