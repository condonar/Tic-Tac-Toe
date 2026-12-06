package webhttp

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"tictactoe/internal/domain/service"
)

type GameHTTPHandler struct {
	service GameService
	log     *slog.Logger
}

type GameService interface {
	CreateGame(ctx context.Context) (service.Game, error)
	GetGame(ctx context.Context, id uuid.UUID) (service.Game, error)
	UpdateGame(ctx context.Context, game service.Game) (service.Game, error)
	DeleteGame(ctx context.Context, id uuid.UUID) error
}

func NewGameHTTPHandler(service GameService, log *slog.Logger) *GameHTTPHandler {
	return &GameHTTPHandler{service: service, log: log}
}

func (h *GameHTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /games", h.CreateGame)
	mux.HandleFunc("GET /games/{id}", h.GetGame)
	mux.HandleFunc("PATCH /games/{id}", h.UpdateGame)
	mux.HandleFunc("DELETE /games/{id}", h.DeleteGame)
}
