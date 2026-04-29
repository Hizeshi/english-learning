package db

import (
	"log"
	"os"

	"github.com/Hizeshi/Concerts/internal/core/logger"
	"github.com/nedpals/supabase-go"
)

func InitSupabase() *supabase.Client {
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_KEY")

	if supabaseURL == "" || supabaseKey == "" {
		log.Fatal("SUPABASE_URL или SUPABASE_KEY не найдены в переменных окружения")
	}

	client := supabase.CreateClient(supabaseURL, supabaseKey)
	logger.Info("Supabase client initialized", "url", supabaseURL)
	return client
}