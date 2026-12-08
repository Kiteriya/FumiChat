package websocket

import (
	"FumiServer/internal/models"
	"encoding/json"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Hub struct {
	route      chan models.Message
	clients    map[string]*Client
	register   chan *Client
	unregister chan *Client
	db         *pgxpool.Pool
}

func NewHub(db *pgxpool.Pool) *Hub {
	return &Hub{
		route:      make(chan models.Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[string]*Client),
		db:         db,
	}
}

// Основной цикл обработки подключений и маршрутизации сообщений
func Run(h *Hub) {
	for {
		select {
		case client := <-h.register:
			h.clients[client.id] = client
			log.Printf("User connected: %s", client.id)

		case client := <-h.unregister:
			if _, ok := h.clients[client.id]; ok {
				delete(h.clients, client.id)
				close(client.send)
				log.Printf("User disconnected: %s", client.id)
			}

		case message := <-h.route:
			sendBytes, err := json.Marshal(message)
			if err != nil {
				log.Printf("Cant marshal json: %v", err)
				continue
			}

			targetClient, ok := h.clients[message.TargetID]
			if !ok {
				continue
			}

			select {
			case targetClient.send <- sendBytes:
			default:
				close(targetClient.send)
				delete(h.clients, targetClient.id)
			}
		}
	}
}
