package models

type Team struct {
	Members  []TeamMember `json:"members"`
	TeamName string       `json:"team_name"`
}
