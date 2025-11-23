package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/untrik/Avito-tech-internship/internal/dto"
	"github.com/untrik/Avito-tech-internship/internal/handlers/helper"
	"github.com/untrik/Avito-tech-internship/internal/models"
	"github.com/untrik/Avito-tech-internship/internal/services"
)

type TeamHandler struct {
	teamService *services.TeamService
}

func NewTeamHandler(teamService *services.TeamService) *TeamHandler {
	return &TeamHandler{teamService: teamService}
}
func (h *TeamHandler) Add(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var team models.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		resp := dto.ErrorResponse{}
		resp.Error.Code = string(models.ErrorCodeValidation)
		resp.Error.Message = "invalid JSON body"
		helper.WriteJSON(w, http.StatusBadRequest, resp)
		return
	}

	createdTeam, err := h.teamService.AddTeam(ctx, team)
	if err != nil {
		helper.MapError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, createdTeam)
}
func (h *TeamHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		resp := dto.ErrorResponse{}
		resp.Error.Code = string(models.ErrorCodeValidation)
		resp.Error.Message = "team_name is empty"
		helper.WriteJSON(w, http.StatusBadRequest, resp)
		return
	}

	team, err := h.teamService.GetTeam(ctx, teamName)
	if err != nil {
		helper.MapError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, team)
}
