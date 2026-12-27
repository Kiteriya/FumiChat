package main

import (
	"FumiServer/internal/database"
	"FumiServer/internal/logHandler"
	"FumiServer/internal/rest"
	"FumiServer/internal/websocket"
	"context"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		logHandler.Critical("JWT_SECRET має містити щонайменше 32 символи", "", nil)
		os.Exit(1)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := database.InitDatabase(ctx); err != nil {
		logHandler.Critical("Не вдалося підготувати базу даних", "", err)
		os.Exit(1)
	}
	defer database.DB.Close()

	hub := websocket.NewHub(database.DB)
	go hub.Run()

	srv := rest.NewServer(database.DB, hub, []byte(secret))
	srv.RegisterRoutes()

	logHandler.Info("Сервер запущено на порту "+port, "")
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		logHandler.Critical("Сервер зупинився", "", err)
		os.Exit(1)
	}
}
