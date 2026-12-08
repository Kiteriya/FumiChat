package main

import (
	"FumiServer/internal/database"
	"FumiServer/internal/rest"
	ws "FumiServer/internal/websocket"
	"context"
	"log"
	"net/http"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Failed to load .env file: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := database.InitDatabase(ctx); err != nil {
		log.Fatalf("Database init failed: %v", err)
	}
	defer database.DB.Close()

	hub := ws.NewHub(database.DB)
	go ws.Run(hub)

	http.HandleFunc("/FumiServer/ws", func(w http.ResponseWriter, r *http.Request) {
		ws.ConnectionHandler(hub, w, r)
	})
	http.HandleFunc("/FumiServer/register", func(w http.ResponseWriter, r *http.Request) {
		rest.RegisterHandler(database.DB, w, r)
	})
	http.HandleFunc("/FumiServer/login", func(w http.ResponseWriter, r *http.Request) {
		rest.LoginHandler(database.DB, w, r)
	})
	http.HandleFunc("/FumiServer/users", func(w http.ResponseWriter, r *http.Request) {
		rest.GetUsersHandler(database.DB, w, r)
	})
	http.HandleFunc("/FumiServer/messages", func(w http.ResponseWriter, r *http.Request) {
		rest.GetMessagesHandler(database.DB, w, r)
	})
	http.HandleFunc("/FumiServer/profile", func(w http.ResponseWriter, r *http.Request) {
		rest.GetProfileHandler(database.DB, w, r)
	})
	http.HandleFunc("/FumiServer/friends/add", func(w http.ResponseWriter, r *http.Request) {
		rest.AddFriendHandler(database.DB, w, r)
	})
	http.HandleFunc("/FumiServer/friends", func(w http.ResponseWriter, r *http.Request) {
		rest.GetFriendsHandler(database.DB, w, r)
	})

	log.Println("Server is running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
