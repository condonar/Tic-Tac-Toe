package webhttp

import (
	"net/http"
)

func (h *GameHTTPHandler) CreateGame(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	h.log.Info("create game request received", "method", r.Method, "path", r.URL.Path)

	domainGame, err := h.service.CreateGame(ctx)
	if err != nil {
		h.errorResponse(w, err)
		return
	}

	response := NewGameResponse(domainGame)

	JSONResponse(w, http.StatusCreated, response)
}
