package models

type User struct {
	IsActive bool   `json:"is_active"`
	TeamName string `json:"team_name"`
	UserID   string `json:"user_id"`
	Username string `json:"username"`
}
