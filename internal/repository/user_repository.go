package repository

import (
	"context"
	"fmt"
	"rizon-backend/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateUser(pool *pgxpool.Pool, user *models.User) (*models.User, error) {
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fmt.Println("Creating user:", user)
	var query string = "INSERT INTO users (email, username) VALUES ($1, $2) RETURNING id, email, username"
	err := pool.QueryRow(ctx, query, user.Email, user.Username).Scan(&user.ID, &user.Email, &user.Username)
	if err != nil {
		return nil, err
	}
	return user, err
}

func GetUserByEmail(pool *pgxpool.Pool, email string) (*models.User, error) {
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var query string = "SELECT id, email, username, created_at, updated_at FROM users WHERE email=$1"
	var user models.User
	err := pool.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.Username, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		fmt.Printf("GetUserByEmail error: %v", err)
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, err
}
