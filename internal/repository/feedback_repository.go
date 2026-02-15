package repository

import (
	"context"
	"fmt"
	"rizon-backend/internal/models"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateFeedback(pool *pgxpool.Pool, feedback *models.Feedback) (*models.Feedback, error) {
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fmt.Println("Creating feedback:", feedback)
	var query string = "INSERT INTO feedback (user_id, feedback) VALUES ($1, $2) RETURNING id, user_id, feedback, created_at, updated_at"
	err := pool.QueryRow(ctx, query, feedback.UserID, feedback.Feedback).Scan(&feedback.ID, &feedback.UserID, &feedback.Feedback, &feedback.CreatedAt, &feedback.UpdatedAt)
	if err != nil {
		fmt.Println("Error creating feedback:", err)
		return nil, err
	}
	return feedback, err
}
