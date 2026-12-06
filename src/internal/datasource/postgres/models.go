package postgres

import "github.com/google/uuid"

type GameModel struct {
	ID    uuid.UUID `db:"id"`
	Cells [][]int32 `db:"cells"`
}
