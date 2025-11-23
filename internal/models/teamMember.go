package models

type TeamMember struct {
	IsActive bool   `json:"is_active"`
	UserID   string `json:"user_id"`
	Username string `json:"username"`
}
