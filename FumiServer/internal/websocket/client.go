package websocket

import (
	"FumiServer/internal/database"
	"FumiServer/internal/models"
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pingPeriod = 54 * time.Second
)

type Client struct {
	id   string
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

// Чтение входящих сообщений от клиента и сохранение в БД
func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		var msg models.Message
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}
		msg.SenderID = c.id

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		if msg.ChatID == "" && msg.TargetID != "" {
			chatID, err := database.GetOrCreateDirectChat(ctx, c.hub.db, c.id, msg.TargetID)
			if err != nil {
				cancel()
				log.Printf("Failed to resolve direct chat: %v", err)
				continue
			}
			msg.ChatID = chatID
		}

		err = database.SaveMessage(ctx, c.hub.db, &msg)
		cancel()

		c.hub.route <- msg
	}
}

// Отправка сообщений клиенту и поддержание соединения через ping
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
