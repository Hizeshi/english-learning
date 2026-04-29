package router

import (
	"github.com/gin-gonic/gin"
	"github.com/Hizeshi/Concerts/internal/features/tickets"
)

func RegisterTicketsRoutes(v1 *gin.RouterGroup, h *tickets.Handler) {
	v1.POST("/tickets", h.GetTickets)
	v1.POST("/tickets/:ticket_id/cancel", h.CancelTicket)
}
