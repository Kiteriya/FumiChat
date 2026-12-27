package websocket

import (
	"FumiServer/internal/logHandler"
	"FumiServer/internal/models"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pingPeriod     = 54 * time.Second
	pongWait       = 60 * time.Second
	maxMessageSize = 32 * 1024
	maxPayloadLen  = 4096
)

type Client struct {
	id   string
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, rawBytes, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		var msg models.Message
		if err := json.Unmarshal(rawBytes, &msg); err != nil {
			logHandler.Warning("Неправильний JSON у WebSocket", c.id, err)
			continue
		}

		if msg.Type != "chat" && msg.Type != "read_receipt" {
			continue
		}

		chatID, err := uuid.Parse(msg.ChatID)
		if err != nil {
			continue
		}
		msg.ChatID = chatID.String()
		msg.SenderID = c.id

		if msg.Type == "read_receipt" {
			c.hub.incoming <- msg
			continue
		}

		msg.Payload = strings.TrimSpace(msg.Payload)
		if msg.Payload == "" {
			continue
		}
		if utf8.RuneCountInString(msg.Payload) > maxPayloadLen {
			c.hub.rejectMessage(msg)
			continue
		}

		c.hub.incoming <- msg
	}
}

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
