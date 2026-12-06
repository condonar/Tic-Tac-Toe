package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *GameService) CreateGame(ctx context.Context) (Game, error) {
	idGame := uuid.New()

	newGame := NewEmptyGame(idGame)
	newGame.ID = idGame

	if err := s.gameRepository.CreateGame(ctx, newGame); err != nil {
		return Game{}, fmt.Errorf("create game: %w", err)
	}

	return newGame, nil
}
