package websocket

import (
	"FumiServer/internal/database"
	"FumiServer/internal/logHandler"
	"FumiServer/internal/models"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const incomingBufferSize = 1024

type Hub struct {
	db         *pgxpool.Pool
	clients    map[string]map[*Client]bool
	register   chan *Client
	unregister chan *Client
	incoming   chan models.Message
	outgoing   chan outgoingEvent
}

type outgoingEvent struct {
	userID string
	data   []byte
}

func NewHub(db *pgxpool.Pool) *Hub {
	return &Hub{
		db:         db,
		clients:    make(map[string]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		incoming:   make(chan models.Message, incomingBufferSize),
		outgoing:   make(chan outgoingEvent),
	}
}

func (h *Hub) BroadcastToChat(ctx context.Context, msg models.Message) {
	memberIDs, err := database.GetChatMemberIDs(ctx, h.db, msg.ChatID)
	if err != nil {
		logHandler.Warning("Не вдалося отримати учасників чату "+msg.ChatID, msg.SenderID, err)
		return
	}
	for _, memberID := range memberIDs {
		h.SendToUser(memberID, msg)
	}
}

func (h *Hub) NotifyChatUpdate(chatID, action string, userIDs []string) {
	for _, userID := range userIDs {
		h.SendToUser(userID, models.ChatUpdateEvent{Type: "chat_update", Action: action, ChatID: chatID})
	}
}

func (h *Hub) rejectMessage(msg models.Message) {
	h.SendToUser(msg.SenderID, models.Message{
		Type:        "message_failed",
		ChatID:      msg.ChatID,
		ClientMsgID: msg.ClientMsgID,
	})
}

func (h *Hub) SendToUser(userID string, event any) {
	data, err := json.Marshal(event)
	if err != nil {
		logHandler.Warning("Не вдалося створити JSON для події WebSocket", userID, err)
		return
	}
	h.outgoing <- outgoingEvent{userID: userID, data: data}
}

func (h *Hub) Run() {
	go h.processMessages()

	for {
		select {
		case client := <-h.register:
			h.addClient(client)
		case client := <-h.unregister:
			h.removeClient(client)
		case event := <-h.outgoing:
			h.deliver(event)
		}
	}
}

func (h *Hub) addClient(client *Client) {
	if h.clients[client.id] == nil {
		h.clients[client.id] = make(map[*Client]bool)
	}
	h.clients[client.id][client] = true
	go logHandler.Info("Користувач підключився", client.id)
}

func (h *Hub) removeClient(client *Client) {
	if !h.clients[client.id][client] {
		return
	}

	delete(h.clients[client.id], client)
	close(client.send)
	if len(h.clients[client.id]) == 0 {
		delete(h.clients, client.id)
	}
	go logHandler.Info("Користувач відключився", client.id)
}

func (h *Hub) deliver(event outgoingEvent) {
	for client := range h.clients[event.userID] {
		select {
		case client.send <- event.data:
		default:
			h.removeClient(client)
		}
	}
}

func (h *Hub) processMessages() {
	for msg := range h.incoming {
		h.processIncomingMessage(msg)
	}
}

func (h *Hub) processIncomingMessage(msg models.Message) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if msg.Type == "read_receipt" {
		if err := database.MarkChatAsRead(ctx, h.db, msg.ChatID, msg.SenderID, msg.LastMessageID); err != nil {
			logHandler.Warning("Не вдалося позначити чат прочитаним", msg.SenderID, err)
		}
		return
	}

	if msg.ClientMsgID != "" {
		found, err := database.FindMessageByClientID(ctx, h.db, &msg)
		if err != nil {
			logHandler.Critical("Не вдалося перевірити повідомлення", msg.SenderID, err)
			return
		}
		if found {
			h.SendToUser(msg.SenderID, msg)
			return
		}
	}

	if err := database.SaveMessage(ctx, h.db, &msg); err != nil {
		if errors.Is(err, database.ErrNotChatMember) {
			logHandler.Warning("Повідомлення відхилено в чаті "+msg.ChatID, msg.SenderID, err)
			h.rejectMessage(msg)
		} else {
			logHandler.Critical("Не вдалося зберегти повідомлення в чаті "+msg.ChatID, msg.SenderID, err)
		}
		return
	}

	h.BroadcastToChat(ctx, msg)
}
