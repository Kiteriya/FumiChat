package models

type ChatItem struct {
	ID              string `json:"id"`
	Type            string `json:"type"`
	Name            string `json:"name"`
	PeerID          string `json:"peer_id,omitempty"`
	AvatarURL       string `json:"avatar_url"`
	LastMessage     string `json:"last_message"`
	LastMessageTime int64  `json:"last_message_time"`
	HasUnread       bool   `json:"has_unread"`
	IsStudyGroup    bool   `json:"is_study_group"`
}

type CreateGroupChatRequest struct {
	Name      string   `json:"name"`
	MemberIDs []string `json:"member_ids"`
}

type GroupMember struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Role      string `json:"role"`
}

type GroupChatResponse struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Name string `json:"name"`
}

type DirectChatRequest struct {
	TargetUserID string `json:"target_user_id"`
}

type AddGroupMembersRequest struct {
	ChatID    string   `json:"chat_id"`
	MemberIDs []string `json:"member_ids"`
}

type RemoveGroupMemberRequest struct {
	ChatID string `json:"chat_id"`
	UserID string `json:"user_id"`
}
