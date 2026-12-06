package postgres

import (
	"context"
	"errors"
	"fmt"

	"tictactoe/internal/domain/service"
	"tictactoe/internal/errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *GameRepository) CreateGame(ctx context.Context, game service.Game) error {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	gameModel := ToDatasourceFromDomain(game)

	query := "INSERT INTO games (id, cells) VALUES ($1, $2)"

	_, err := r.pool.Exec(ctx, query, gameModel.ID, gameModel.Cells)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("save game %s: %w: %w", game.ID, apperrors.ErrConflict, err)
		}
		return fmt.Errorf("save game %s: %w: %w", game.ID, apperrors.ErrInternal, err)
	}

	return nil
}

func (r *GameRepository) UpdateGame(ctx context.Context, game service.Game) error {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	gameModel := ToDatasourceFromDomain(game)

	query := "UPDATE games SET cells = $2 WHERE id = $1"

	tag, err := r.pool.Exec(ctx, query, gameModel.ID, gameModel.Cells)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("update game: %s: %w: %w", game.ID, apperrors.ErrConflict, err)
		}
		return fmt.Errorf("update game: %s: %w: %w", game.ID, apperrors.ErrInternal, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("update game: %s: %w", game.ID, apperrors.ErrNotFound)
	}

	return nil
}

func (r *GameRepository) GetGame(ctx context.Context, id uuid.UUID) (service.Game, error) {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	query := "SELECT id, cells FROM games WHERE id = $1"

	rows, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return service.Game{}, fmt.Errorf("query game %s: %w: %w", id, apperrors.ErrInternal, err)
	}

	gameModel, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[GameModel])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return service.Game{}, fmt.Errorf("game not found: %s: %w: %w", id, apperrors.ErrNotFound, err)
		}
		return service.Game{}, fmt.Errorf("query game %s: %w: %w", id, apperrors.ErrInternal, err)
	}

	game := FromDatasourceToDomain(gameModel)

	return game, nil
}

func (r *GameRepository) DeleteGame(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, r.OpTimeout())
	defer cancel()

	query := "DELETE FROM games WHERE id = $1"

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete game %s: %w: %w", id, apperrors.ErrInternal, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("delete game %s: %w", id, apperrors.ErrNotFound)
	}

	return nil
}
