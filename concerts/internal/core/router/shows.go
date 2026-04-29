package router

import (
	"github.com/gin-gonic/gin"
	"github.com/Hizeshi/Concerts/internal/features/shows"
)

func RegisterShowsRoutes(v1 *gin.RouterGroup, h *shows.Handler) {
	group := v1.Group("/concerts/:concert_id/shows/:show_id")
	{
		group.GET("/seating", h.GetSeating)
		group.POST("/reservation", h.CreateReservation)
		group.POST("/booking", h.CreateBooking)
	}
}