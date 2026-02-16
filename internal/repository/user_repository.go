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
	var query string = "INSERT INTO users (email, username, token) VALUES ($1, $2, $3) RETURNING id, email, username"
	err := pool.QueryRow(ctx, query, user.Email, user.Username, user.Token).Scan(&user.ID, &user.Email, &user.Username)
	if err != nil {
		return nil, err
	}
	return user, err
}

func UpdateUser(pool *pgxpool.Pool, user *models.User) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	query := `
        UPDATE users
        SET token=$1, used=$2, updated_at=NOW()
        WHERE email=$3
        RETURNING id, username, email, token, used, created_at, updated_at
    `

	var updatedUser models.User
	err := pool.QueryRow(ctx, query, user.Token, user.Used, user.Email).Scan(
		&updatedUser.ID,
		&updatedUser.Username,
		&updatedUser.Email,
		&updatedUser.Token,
		&updatedUser.Used,
		&updatedUser.CreatedAt,
		&updatedUser.UpdatedAt,
	)
	fmt.Printf("updateUser %v", err)
	if err != nil {
		return nil, err
	}

	return &updatedUser, nil
}

func GetUserByEmail(pool *pgxpool.Pool, email string) (*models.User, error) {
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var query string = "SELECT id, email, username, used, created_at, updated_at FROM users WHERE email=$1"
	var user models.User
	err := pool.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.Username, &user.Used, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, err
}
func GetUserById(pool *pgxpool.Pool, id string) (*models.User, error) {
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var query string = "SELECT id, email, username, used, created_at, updated_at FROM users WHERE id=$1"
	var user models.User
	err := pool.QueryRow(ctx, query, id).Scan(&user.ID, &user.Email, &user.Username, &user.Used, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		fmt.Printf("GetUserById error: %v", err)
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, err
}
