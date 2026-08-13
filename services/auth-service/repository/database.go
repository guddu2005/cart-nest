package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDatabase(databaseURL string) (*pgxpool.Pool, error) {

	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)

	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	err = pool.Ping(context.Background())

	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return pool, nil
}