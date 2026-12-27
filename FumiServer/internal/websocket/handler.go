package websocket

import (
	"FumiServer/internal/logHandler"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func ConnectionHandler(h *Hub, w http.ResponseWriter, r *http.Request, userID string) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logHandler.Warning("Не вдалося відкрити з'єднання WebSocket", userID, err)
		return
	}

	client := &Client{
		id:   userID,
		hub:  h,
		conn: conn,
		send: make(chan []byte, 256),
	}

	client.hub.register <- client
	go client.ReadPump()
	go client.WritePump()
}
