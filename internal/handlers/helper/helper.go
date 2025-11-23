package helper

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/untrik/Avito-tech-internship/internal/dto"
	"github.com/untrik/Avito-tech-internship/internal/models"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func MapError(w http.ResponseWriter, err error) {
	var mErr *models.Error
	resp := dto.ErrorResponse{}

	if errors.As(err, &mErr) {
		resp.Error.Code = string(mErr.Code)
		resp.Error.Message = mErr.Message

		switch mErr.Code {
		case models.ErrorCodeValidation:
			WriteJSON(w, http.StatusBadRequest, resp)
			return
		case models.ErrorCodeNotFound:
			WriteJSON(w, http.StatusNotFound, resp)
			return
		case models.ErrorCodeMerged,
			models.ErrorCodeNotAssigned,
			models.ErrorNoCandidate,
			models.ErrorCodeAlreadyExists:
			WriteJSON(w, http.StatusConflict, resp)
			return
		default:
			WriteJSON(w, http.StatusInternalServerError, resp)
			return
		}
	}
	resp.Error.Code = "INTERNAL"
	resp.Error.Message = "internal server error"
	WriteJSON(w, http.StatusInternalServerError, resp)
}
