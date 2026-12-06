package service

import (
	"context"
	"fmt"
)

func (s *GameService) UpdateGame(ctx context.Context, game Game) (Game, error) {
	idGame := game.ID

	currentGame, err := s.gameRepository.GetGame(ctx, idGame)
	if err != nil {
		return Game{}, fmt.Errorf("get game: %s: %w", idGame, err)
	}

	if err := s.validateBoard(currentGame, game); err != nil {
		return Game{}, fmt.Errorf("validate board: %w", err)
	}

	if s.isGameOver(game) {
		if err := s.gameRepository.UpdateGame(ctx, game); err != nil {
			return Game{}, fmt.Errorf("save game: %w", err)
		}
		return game, nil
	}

	currentGame, err = s.nextMove(game)
	if err != nil {
		return Game{}, fmt.Errorf("nex move: %w", err)
	}

	if err := s.gameRepository.UpdateGame(ctx, currentGame); err != nil {
		return Game{}, fmt.Errorf("save game: %w", err)
	}

	return currentGame, nil
}
