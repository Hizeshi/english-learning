package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	supabase "github.com/nedpals/supabase-go"

	"github.com/Hizeshi/Concerts/internal/features/concerts"
	"github.com/Hizeshi/Concerts/internal/features/shows"
	"github.com/Hizeshi/Concerts/internal/features/tickets"
)

func SetupRouter(client *supabase.Client) *gin.Engine {
	app := gin.Default()

	v1 := app.Group("/api/v1")
	{
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "pong"})
		})

		concertsRepo := concerts.NewRepository(client)
		concertsService := concerts.NewService(concertsRepo)
		concertsHandler := concerts.NewHandler(concertsService)
		RegisterConcertsRoutes(v1, concertsHandler)

		showsRepo := shows.NewRepository(client)
		showsService := shows.NewService(showsRepo)
		showsHandler := shows.NewHandler(showsService)
		RegisterShowsRoutes(v1, showsHandler)

		ticketsRepo := tickets.NewRepository(client)
		ticketsService := tickets.NewService(ticketsRepo)
		ticketsHandler := tickets.NewHandler(ticketsService)
		RegisterTicketsRoutes(v1, ticketsHandler)
	}

	return app
}