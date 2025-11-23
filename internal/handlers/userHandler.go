package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/untrik/Avito-tech-internship/internal/dto"
	"github.com/untrik/Avito-tech-internship/internal/handlers/helper"
	"github.com/untrik/Avito-tech-internship/internal/models"
	"github.com/untrik/Avito-tech-internship/internal/services"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}
func (h *UserHandler) GetReviews(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		resp := dto.ErrorResponse{}
		resp.Error.Code = string(models.ErrorCodeValidation)
		resp.Error.Message = "user_id is empty"
		helper.WriteJSON(w, http.StatusBadRequest, resp)
		return
	}

	team, err := h.userService.GetReview(ctx, userID)
	if err != nil {
		helper.MapError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, team)
}
func (h *UserHandler) SetIsActive(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.SetIsActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		resp := dto.ErrorResponse{}
		resp.Error.Code = string(models.ErrorCodeValidation)
		resp.Error.Message = "invalid JSON body"
		helper.WriteJSON(w, http.StatusBadRequest, resp)
		return
	}

	pullRequest, err := h.userService.SetIsActive(ctx, req.UserID, req.IsActive)
	if err != nil {
		helper.MapError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, pullRequest)
}
