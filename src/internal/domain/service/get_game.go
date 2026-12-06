package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *GameService) GetGame(ctx context.Context, id uuid.UUID) (Game, error) {
	game, err := s.gameRepository.GetGame(ctx, id)
	if err != nil {
		return Game{}, fmt.Errorf("get game: %w", err)
	}

	return game, nil
}
