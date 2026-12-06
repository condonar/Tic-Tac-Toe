package service

import (
	"context"

	"github.com/google/uuid"
)

type GameService struct {
	gameRepository GameRepository
}

type GameRepository interface {
	CreateGame(ctx context.Context, game Game) error
	GetGame(ctx context.Context, id uuid.UUID) (Game, error)
	UpdateGame(ctx context.Context, game Game) error
	DeleteGame(ctx context.Context, id uuid.UUID) error
}

func NewGameService(gameRepository GameRepository) *GameService {
	return &GameService{
		gameRepository: gameRepository,
	}
}
