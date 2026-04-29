package router

import (
	"github.com/gin-gonic/gin"
	"github.com/Hizeshi/Concerts/internal/features/concerts"
)

func RegisterConcertsRoutes(v1 *gin.RouterGroup, h *concerts.Handler) {
	v1.GET("/concerts", h.GetConcerts)
	v1.GET("/concerts/:concert_id", h.GetConcert)
}
