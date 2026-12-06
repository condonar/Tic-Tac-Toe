package webhttp

import (
	"fmt"
	"net/http"
	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
)

func (h *GameHTTPHandler) GetGame(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idGame, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		h.errorResponse(w, fmt.Errorf("failed to parse id: %w: %w", apperrors.ErrBadRequest, err))
		return
	}

	domainGame, err := h.service.GetGame(ctx, idGame)
	if err != nil {
		h.errorResponse(w, err)
		return
	}

	response := NewGameResponse(domainGame)

	JSONResponse(w, http.StatusOK, response)
}
