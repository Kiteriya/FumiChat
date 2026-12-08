package models

import "github.com/google/uuid"

type User struct {
	Id       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Password string    `json:"password"`
}

type UserItem struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type UserProfile struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Bio          string `json:"bio"`
	AvatarURL    string `json:"avatar_url"`
	FriendStatus string `json:"friend_status"`
}

type FriendRequest struct {
	TargetID string `json:"target_id"`
}
