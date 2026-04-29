package concerts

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


func (h *Handler) GetConcerts(c *gin.Context) {
	concerts, err := h.service.GetConcertsList()
	if err != nil {
		logger.Error("Failed to fetch concerts", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch concerts: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, domain.ConcertsListResponse{Concerts: concerts})
}

func (h *Handler) GetConcert(c *gin.Context) {
	id := c.Param("concert_id")
	concert, err := h.service.GetConcertByID(id)
	if err != nil {
		logger.Error("Failed to fetch concert by ID", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if concert == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "A concert with this ID does not exist"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"concert": concert})
}