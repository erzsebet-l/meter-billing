package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	db *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Storage, error) {
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать пул подключений к PostgreSQL: %w", err)
	}
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("не удалось подключиться к PostgreSQL: %w", err)
	}
	storage := &Storage{db: db}
	if err := storage.initTables(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return storage, nil
}

func (s *Storage) Close() { s.db.Close() }

func (s *Storage) initTables(ctx context.Context) error {
	if _, err := s.db.Exec(ctx, schemaSQL); err != nil {
		return fmt.Errorf("не удалось инициализировать схемы PostgreSQL: %w", err)
	}
	return nil
}
