package service

import (
	"errors"
	"fmt"

	"tictactoe/internal/errors"
)

func (s *GameService) nextMove(game Game) (Game, error) {
	if s.isGameOver(game) {
		return Game{}, errors.New("NextMove: game already over")
	}

	board := copyBoard(game.Board.Cells)
	bestScore := -2
	bestRow, bestCol := -1, -1

	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			if board[r][c] != Empty {
				continue
			}
			board[r][c] = PlayerO
			score := minimax(board, false)
			board[r][c] = Empty

			if score > bestScore {
				bestScore = score
				bestRow, bestCol = r, c
			}
		}
	}
	if bestRow < 0 {
		return Game{}, errors.New("NextMove: no valid moves")
	}

	board[bestRow][bestCol] = PlayerO

	updated := NewGame(game.ID, Board{Cells: board})

	return updated, nil
}

func (s *GameService) validateBoard(current Game, updated Game) error {
	if current.ID != updated.ID {
		return fmt.Errorf("Validateboard: id mismatch: %w", apperrors.ErrValidation)
	}

	cur := current.Board.Cells
	upd := updated.Board.Cells

	if !isValidShape(upd) {
		return fmt.Errorf("Validateboard: invalid board size: %w", apperrors.ErrInvalidArgument)
	}

	newMoves := 0

	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			cell := upd[r][c]

			if cell != Empty && cell != PlayerX && cell != PlayerO {
				return fmt.Errorf("Validateboard: invalid cell value: %w", apperrors.ErrInvalidArgument)
			}

			if cur[r][c] != Empty {
				if upd[r][c] != cur[r][c] {
					return fmt.Errorf("Validateboard: board was altered: %w", apperrors.ErrValidation)
				}
			} else if upd[r][c] != Empty {
				newMoves++
				if upd[r][c] != PlayerX {
					return fmt.Errorf("Validateboard: expected X move: %w", apperrors.ErrValidation)
				}
			}
		}
	}

	if newMoves != 1 {
		return fmt.Errorf("Validateboard: expected exactly one new move: %w", apperrors.ErrValidation)
	}

	return nil
}

func (s *GameService) isGameOver(game Game) bool {
	board := game.Board.Cells

	if hasWinner(board) {
		return true
	}

	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			if board[r][c] == Empty {
				return false
			}
		}
	}
	return true
}
