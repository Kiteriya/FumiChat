package models

type Message struct {
	ID            string `json:"id,omitempty"`
	ClientMsgID   string `json:"client_msg_id,omitempty"`
	Type          string `json:"type"`
	ChatID        string `json:"chat_id,omitempty"`
	SenderID      string `json:"sender_id,omitempty"`
	SenderName    string `json:"sender_name,omitempty"`
	Payload       string `json:"payload,omitempty"`
	Timestamp     int64  `json:"timestamp,omitempty"`
	LastMessageID string `json:"last_message_id,omitempty"`
}

type ChatUpdateEvent struct {
	Type   string `json:"type"`
	Action string `json:"action"`
	ChatID string `json:"chat_id"`
}

type FriendRequestEvent struct {
	Type     string    `json:"type"`
	Action   string    `json:"action"`
	FromUser *UserItem `json:"from_user,omitempty"`
}
