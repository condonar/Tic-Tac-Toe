package webhttp

import "tictactoe/internal/domain/service"

type Board struct {
	Cells [][]int `json:"cells"`
}

type GameRequest struct {
	Board Board `json:"board"`
}

type GameDTOResponse struct {
	ID    string `json:"id"`
	Board Board  `json:"board"`
}

func NewGameResponse(game service.Game) GameDTOResponse {
	return GameDTOResponse{
		ID:    game.ID.String(),
		Board: Board{Cells: game.Board.Cells},
	}
}
