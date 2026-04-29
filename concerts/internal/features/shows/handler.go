package shows

import (
	"net/http"
	"strings"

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


// GET /api/v1/concerts/:concert_id/shows/:show_id/seating
func (h *Handler) GetSeating(c *gin.Context) {
	concertID := c.Param("concert_id")
	showID := c.Param("show_id")

	exists, err := h.service.repo.ShowExists(concertID, showID)
	if err != nil {
		logger.Error("Failed to check if show exists", "concert_id", concertID, "show_id", showID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "A concert or show with this ID does not exist"})
		return
	}

	seating, err := h.service.GetSeatingWithExpiry(concertID, showID)
	if err != nil {
		logger.Error("Failed to get seating with expiry", "concert_id", concertID, "show_id", showID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, seating)
}

// POST /api/v1/concerts/:concert_id/shows/:show_id/reservation
func (h *Handler) CreateReservation(c *gin.Context) {
	concertID := c.Param("concert_id")
	showID := c.Param("show_id")

	exists, err := h.service.repo.ShowExists(concertID, showID)
	if err != nil {
		logger.Error("Failed to check if show exists (Reservation)", "concert_id", concertID, "show_id", showID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "A concert or show with this ID does not exist"})
		return
	}

	var req domain.ReservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":  "Validation failed",
			"fields": gin.H{"reservations": "The reservations field is required."},
		})
		return
	}

	if req.Duration != 0 && (req.Duration < 1 || req.Duration > 300) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":  "Validation failed",
			"fields": gin.H{"duration": "The duration must be between 1 and 300."},
		})
		return
	}

	response, statusCode, errField := h.service.CreateReservation(concertID, showID, req)

	switch statusCode {
	case 201:
		c.JSON(http.StatusCreated, response)
	case 403:
		c.JSON(http.StatusForbidden, gin.H{"error": "Invalid reservation token"})
	case 422:
		if errField != "" {
			fieldParts := strings.Split(errField, "_")
			if len(fieldParts) >= 4 && fieldParts[2] == "row" {
				if fieldParts[3] == "invalid" {
					c.JSON(http.StatusUnprocessableEntity, gin.H{
						"error":  "Validation failed",
						"fields": gin.H{"reservations": "Seat " + fieldParts[1] + " in row " + fieldParts[4] + " is invalid."},
					})
				} else {
					c.JSON(http.StatusUnprocessableEntity, gin.H{
						"error":  "Validation failed",
						"fields": gin.H{"reservations": "Seat " + fieldParts[1] + " in row " + fieldParts[4] + " is already taken."},
					})
				}
			} else {
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"error":  "Validation failed",
					"fields": gin.H{"duration": "The duration must be between 1 and 300."},
				})
			}
		}
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
	}
}

// POST /api/v1/concerts/:concert_id/shows/:show_id/booking
func (h *Handler) CreateBooking(c *gin.Context) {
	concertID := c.Param("concert_id")
	showID := c.Param("show_id")

	exists, err := h.service.repo.ShowExists(concertID, showID)
	if err != nil {
		logger.Error("Failed to check if show exists (Booking)", "concert_id", concertID, "show_id", showID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "A concert or show with this ID does not exist"})
		return
	}

	var req domain.BookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":  "Validation failed",
			"fields": gin.H{"reservation_token": "The reservation token field is required."},
		})
		return
	}

	fields := gin.H{}
	if req.ReservationToken == "" {
		fields["reservation_token"] = "The reservation_token field is required."
	}
	if req.Name == "" {
		fields["name"] = "The name field is required."
	}
	if req.Address == "" {
		fields["address"] = "The address field is required."
	}
	if req.City == "" {
		fields["city"] = "The city field is required."
	}
	if req.Zip == "" {
		fields["zip"] = "The zip field is required."
	}
	if req.Country == "" {
		fields["country"] = "The country field is required."
	}
	if len(fields) > 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Validation failed", "fields": fields})
		return
	}

	tickets, statusCode := h.service.CreateBooking(concertID, showID, req)

	switch statusCode {
	case 201:
		c.JSON(http.StatusCreated, gin.H{"tickets": tickets})
	case 401:
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
	}
}
