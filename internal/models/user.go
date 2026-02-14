package models

type User struct {
	ID        string `json:"ID" db:"id"`
	Username  string `json:"Username" db:"username"`
	Email     string `json:"Email" db:"email"`
	CreatedAt string `json:"CreatedAt" db:"created_at"`
	UpdatedAt string `json:"UpdatedAt" db:"updated_at"`
}
