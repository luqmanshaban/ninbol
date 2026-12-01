package core

import "time"

type User struct {
	ID                 string    `json:"id"`
	Names              string    `json:"names"`
	UserName           string    `json:"username"`
	Role               string    `json:"role"`
	AvatarUrl          string    `json:"avatar_url"`
	GithubID           int64     `json:"github_id"`
	Email              []byte    `json:"email"`
	GithubAccessToken  []byte    `json:"github_access_token"`
	GithubRefreshToken []byte    `json:"github_refresh_token"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
