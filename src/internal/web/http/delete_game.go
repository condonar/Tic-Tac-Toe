package webhttp

import (
	"fmt"
	"net/http"
	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
)

func (h *GameHTTPHandler) DeleteGame(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idGame, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		h.errorResponse(w, fmt.Errorf("failed to parse id: %w: %w", apperrors.ErrBadRequest, err))
		return
	}

	if err := h.service.DeleteGame(ctx, idGame); err != nil {
		h.errorResponse(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
