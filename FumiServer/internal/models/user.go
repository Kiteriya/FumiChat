package models

import "github.com/google/uuid"

type User struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Group     string    `json:"group"`
	Password  string    `json:"password"`
}

type UserItem struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

type UserProfile struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Name         string `json:"name"`
	Email        string `json:"email,omitempty"`
	Group        string `json:"group"`
	Bio          string `json:"bio"`
	AvatarURL    string `json:"avatar_url"`
	FriendStatus string `json:"friend_status"`
}

type UpdateProfileRequest struct {
	Bio string `json:"bio"`
}

type AddFriendRequest struct {
	TargetID string `json:"target_id"`
}

type StudyGroupRequest struct {
	Group string `json:"group"`
}
