package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/untrik/Avito-tech-internship/internal/dto"
	"github.com/untrik/Avito-tech-internship/internal/handlers/helper"
	"github.com/untrik/Avito-tech-internship/internal/models"
	"github.com/untrik/Avito-tech-internship/internal/services"
)

type PullRequestHandler struct {
	prService *services.PullRequestService
}

func NewPullRequestHandler(prService *services.PullRequestService) *PullRequestHandler {
	return &PullRequestHandler{prService: prService}
}

func (h *PullRequestHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.CreatePRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		resp := dto.ErrorResponse{}
		resp.Error.Code = string(models.ErrorCodeValidation)
		resp.Error.Message = "invalid JSON body"
		helper.WriteJSON(w, http.StatusBadRequest, resp)
		return
	}

	pullRequest, err := h.prService.Create(ctx, req.PullRequestID, req.PullRequestName, req.AuthorID)
	if err != nil {
		helper.MapError(w, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, pullRequest)
}
func (h *PullRequestHandler) Merge(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req dto.MergePRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		resp := dto.ErrorResponse{}
		resp.Error.Code = string(models.ErrorCodeValidation)
		resp.Error.Message = "invalid JSON body"
		helper.WriteJSON(w, http.StatusBadRequest, resp)
		return
	}
	pullRequest, err := h.prService.Merge(ctx, req.PullRequestID)
	if err != nil {
		helper.MapError(w, err)
		return
	}
	helper.WriteJSON(w, http.StatusOK, pullRequest)
}
func (h *PullRequestHandler) Reassign(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req dto.ReassignPRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		resp := dto.ErrorResponse{}
		resp.Error.Code = string(models.ErrorCodeValidation)
		resp.Error.Message = "invalid JSON body"
		helper.WriteJSON(w, http.StatusBadRequest, resp)
		return
	}
	pullRequest, err := h.prService.ReassignReviewer(ctx, req.PullRequestID, req.OldReviewerID)
	if err != nil {
		helper.MapError(w, err)
		return
	}
	helper.WriteJSON(w, http.StatusOK, pullRequest)
}
