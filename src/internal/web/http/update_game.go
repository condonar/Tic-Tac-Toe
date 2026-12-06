package webhttp

import (
	"encoding/json"
	"fmt"
	"net/http"
	apperrors "tictactoe/internal/errors"

	"github.com/google/uuid"
)

func (h *GameHTTPHandler) UpdateGame(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idGame, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		h.errorResponse(w, fmt.Errorf("failed parse id: %w: %w", apperrors.ErrBadRequest, err))
		return
	}

	var request GameRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		h.errorResponse(w, fmt.Errorf("failed to decode JSON: %w: %w", apperrors.ErrBadRequest, err))
		return
	}

	domainGame := FromWebToDomain(request)
	domainGame.ID = idGame

	domainGame, err = h.service.UpdateGame(ctx, domainGame)
	if err != nil {
		h.errorResponse(w, err)
		return
	}

	response := NewGameResponse(domainGame)

	JSONResponse(w, http.StatusOK, response)
}
