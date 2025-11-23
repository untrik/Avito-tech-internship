package repository

import "errors"

var (
	ErrUserNotFound             = errors.New("user not found")
	ErrTeamNotFound             = errors.New("team not found")
	ErrTeamAlreadyExists        = errors.New("team already exists")
	ErrPullRequestNotFound      = errors.New("pullRequest not found")
	ErrPullRequestAlreadyExists = errors.New("pullRequest already exists")
)
