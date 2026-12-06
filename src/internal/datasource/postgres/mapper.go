package postgres

import (
	"tictactoe/internal/domain/service"
)

func ToDatasourceFromDomain(game service.Game) GameModel {
	return GameModel{
		ID:    game.ID,
		Cells: ToInt32Cells(game.Board.Cells),
	}
}

func FromDatasourceToDomain(game GameModel) service.Game {
	return service.Game{
		ID: game.ID,
		Board: service.Board{
			Cells: ToIntCells(game.Cells),
		},
	}
}

func ToInt32Cells(src [][]int) [][]int32 {
	if src == nil {
		return nil
	}
	dst := make([][]int32, len(src))
	for i := range src {
		dst[i] = make([]int32, len(src[i]))
		for j := range src[i] {
			dst[i][j] = int32(src[i][j])
		}
	}
	return dst
}

func ToIntCells(src [][]int32) [][]int {
	if src == nil {
		return nil
	}
	dst := make([][]int, len(src))
	for i := range src {
		dst[i] = make([]int, len(src[i]))
		for j := range src[i] {
			dst[i][j] = int(src[i][j])
		}
	}
	return dst
}
