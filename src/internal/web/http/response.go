package webhttp

import (
	"encoding/json"
	"errors"
	"net/http"

	apperrors "tictactoe/internal/errors"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func JSONResponse(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *GameHTTPHandler) errorResponse(w http.ResponseWriter, err error) {
	h.log.Error("http error", "err", err)

	status := http.StatusInternalServerError
	msg := apperrors.ErrInternal.Error()
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		status = http.StatusNotFound
		msg = apperrors.ErrNotFound.Error()
	case errors.Is(err, apperrors.ErrConflict):
		status = http.StatusConflict
		msg = apperrors.ErrConflict.Error()
	case errors.Is(err, apperrors.ErrInvalidArgument):
		status = http.StatusBadRequest
		msg = apperrors.ErrInvalidArgument.Error()
	case errors.Is(err, apperrors.ErrValidation):
		status = http.StatusBadRequest
		msg = apperrors.ErrValidation.Error()
	case errors.Is(err, apperrors.ErrBadRequest):
		status = http.StatusBadRequest
		msg = apperrors.ErrBadRequest.Error()
	}

	JSONResponse(w, status, ErrorResponse{Error: msg})
}
