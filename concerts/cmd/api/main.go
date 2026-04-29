package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/Hizeshi/Concerts/internal/core/db"
	"github.com/Hizeshi/Concerts/internal/core/logger"
	"github.com/Hizeshi/Concerts/internal/core/router"
	"github.com/Hizeshi/Concerts/internal/core/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден, используются системные переменные")
	}

	logger.Init()
	client := db.InitSupabase()
	app := router.SetupRouter(client)
	srv := server.NewServer(app)

	if err := srv.Run(); err != nil {
		log.Fatalf("Ошибка при запуске сервера: %v", err)
	}
}