package webhttp

import (
	"tictactoe/internal/domain/service"
)

func ToWebFromDomain(game service.Game) GameDTOResponse {
	return GameDTOResponse{
		ID: game.ID.String(),
		Board: Board{
			Cells: copyCells(game.Board.Cells),
		},
	}
}

func FromWebToDomain(game GameRequest) service.Game {
	return service.Game{
		Board: service.Board{
			Cells: copyCells(game.Board.Cells),
		},
	}
}

func copyCells(src [][]int) [][]int {
	if src == nil {
		return nil
	}
	dst := make([][]int, len(src))
	for i := range src {
		dst[i] = make([]int, len(src[i]))
		copy(dst[i], src[i])
	}
	return dst
}
