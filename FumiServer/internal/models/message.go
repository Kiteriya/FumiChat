package models

type Message struct {
	ID        string `json:"id,omitempty"`
	Type      string `json:"type"`
	ChatID    string `json:"chat_id"`
	SenderID  string `json:"sender_id"`
	TargetID  string `json:"target_id,omitempty"`
	Payload   string `json:"payload"`
	Timestamp int64  `json:"timestamp"`
}
