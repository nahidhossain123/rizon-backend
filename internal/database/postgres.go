package database

import (
	"context"
	"log"
	"rizon-backend/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB(databaseUrl string) (*pgxpool.Pool, error) {
	var ctx context.Context = context.Background()

	var config *config.Config
	var error error
	config, error = pgxpool.ParseConfig(databaseUrl)
	if error != nil {
		log.Println("Error parsing database URL:", error)
		return nil, error
	}

	pool, error := pgxpool.NewWithConfig(ctx, config)
	if error != nil {
		log.Println("Error connecting to the database:", error)
		return nil, error
	}

	error = pool.Ping(ctx)
	if error != nil {
		log.Println("Error pinging the database:", error)
		return nil, error
	}
	log.Println("Successfully connected to the database")
	return pool, nil
}
