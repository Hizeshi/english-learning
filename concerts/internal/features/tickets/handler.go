package tickets

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/Hizeshi/Concerts/internal/core/domain"
	"github.com/Hizeshi/Concerts/internal/core/logger"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}


// POST /api/v1/tickets
func (h *Handler) GetTickets(c *gin.Context) {
	var req domain.GetTicketsRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Code == "" || req.Name == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	tickets, found, err := h.service.GetTicketsByCodeAndName(req.Code, req.Name)
	if err != nil {
		logger.Error("Failed to get tickets by code and name", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !found || len(tickets) == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tickets": tickets})
}

// POST /api/v1/tickets/:ticket_id/cancel
func (h *Handler) CancelTicket(c *gin.Context) {
	ticketID := c.Param("ticket_id")

	var req domain.CancelTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Code == "" || req.Name == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	cancelled, notFound, err := h.service.CancelTicket(ticketID, req.Code, req.Name)
	if err != nil {
		logger.Error("Failed to cancel ticket", "ticket_id", ticketID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if notFound {
		c.JSON(http.StatusNotFound, gin.H{"error": "A ticket with this ID does not exist"})
		return
	}
	if !cancelled {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	c.Status(http.StatusNoContent)
}
