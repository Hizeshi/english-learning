package shows

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"strings"
	"time"

	"github.com/Hizeshi/Concerts/internal/core/domain"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}
func generateToken() (string, error) {
	b := make([]byte, 10)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	token := base32.StdEncoding.EncodeToString(b)
	token = strings.ToUpper(token)
	if len(token) > 10 {
		token = token[:10]
	}
	return token, nil
}

func parseExpiry(s string) time.Time {
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func (s *Service) GetSeatingWithExpiry(concertID, showID string) (*domain.SeatingResponse, error) {
	rows, err := s.repo.GetRowsByShow(showID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var result []domain.Row

	for _, row := range rows {
		seats, err := s.repo.GetSeatsByRow(row.ID)
		if err != nil {
			return nil, err
		}

		var unavailable []int
		for _, seat := range seats {
			if seat.TicketID != nil {
				unavailable = append(unavailable, seat.Number)
			} else if seat.ReservationID != nil {
				reservation, err := s.repo.GetReservationByIDDirect(*seat.ReservationID)
				if err != nil {
					return nil, err
				}
				if reservation != nil && parseExpiry(reservation.ExpiresAt).After(now) {
					unavailable = append(unavailable, seat.Number)
				}
			}
		}

		if unavailable == nil {
			unavailable = []int{}
		}

		result = append(result, domain.Row{
			ID:   row.ID,
			Name: row.Name,
			Seats: domain.Seats{
				Total:       len(seats),
				Unavailable: unavailable,
			},
		})
	}

	if result == nil {
		result = []domain.Row{}
	}

	return &domain.SeatingResponse{Rows: result}, nil
}

func (s *Service) CreateReservation(concertID, showID string, req domain.ReservationRequest) (*domain.ReservationResponse, int, string) {
	duration := req.Duration
	if duration <= 0 {
		duration = 300
	}
	if duration < 1 || duration > 300 {
		return nil, 422, "duration"
	}

	expiresAt := time.Now().Add(time.Duration(duration) * time.Second)

	var reservationID int
	var token string

	if req.ReservationToken != "" {
		existing, err := s.repo.GetReservationByToken(req.ReservationToken)
		if err != nil || existing == nil {
			return nil, 403, ""
		}
		reservationID = existing.ID
		token = existing.Token

		if err := s.repo.ClearSeatsByReservation(reservationID); err != nil {
			return nil, 500, ""
		}
		if err := s.repo.UpdateReservationExpiry(reservationID, expiresAt); err != nil {
			return nil, 500, ""
		}
	} else {
		var err error
		token, err = generateToken()
		if err != nil {
			return nil, 500, ""
		}
		reservationID, err = s.repo.CreateReservation(token, expiresAt)
		if err != nil || reservationID == 0 {
			return nil, 500, ""
		}
	}

	if len(req.Reservations) == 0 {
		return &domain.ReservationResponse{
			Reserved:         true,
			ReservationToken: token,
			ReservedUntil:    expiresAt.UTC().Format(time.RFC3339),
		}, 201, ""
	}

	for _, sp := range req.Reservations {
		seatID, err := s.repo.FindSeatID(sp.Row, sp.Seat, showID)
		if err != nil {
			return nil, 500, ""
		}
		if seatID == 0 {
			return nil, 422, fmt.Sprintf("seat_%d_row_%d_invalid", sp.Seat, sp.Row)
		}

		ok, err := s.repo.ReserveSeat(seatID, reservationID)
		if err != nil {
			return nil, 500, ""
		}
		if !ok {
			return nil, 422, fmt.Sprintf("seat_%d_row_%d_taken", sp.Seat, sp.Row)
		}
	}

	return &domain.ReservationResponse{
		Reserved:         true,
		ReservationToken: token,
		ReservedUntil:    expiresAt.UTC().Format(time.RFC3339),
	}, 201, ""
}

func (s *Service) CreateBooking(concertID, showID string, req domain.BookingRequest) ([]domain.Ticket, int) {
	if req.ReservationToken == "" {
		return nil, 401
	}

	reservation, err := s.repo.GetReservationByToken(req.ReservationToken)
	if err != nil || reservation == nil {
		return nil, 401
	}

	if time.Now().After(parseExpiry(reservation.ExpiresAt)) {
		return nil, 401
	}

	seats, err := s.repo.GetReservedSeatsByReservation(reservation.ID, showID)
	if err != nil {
		return nil, 500
	}

	bookingID, err := s.repo.CreateBooking(req.Name, req.Address, req.City, req.Zip, req.Country)
	if err != nil || bookingID == 0 {
		return nil, 500
	}

	show, err := s.repo.GetShow(showID)
	if err != nil || show == nil {
		return nil, 500
	}
	concert, err := s.repo.GetConcert(show.ConcertID)
	if err != nil || concert == nil {
		return nil, 500
	}
	location, err := s.repo.GetLocation(concert.LocationID)
	if err != nil || location == nil {
		return nil, 500
	}

	var tickets []domain.Ticket

	for _, seat := range seats {
		code, err := generateToken()
		if err != nil {
			return nil, 500
		}

		ticketID, err := s.repo.CreateTicket(code, bookingID)
		if err != nil || ticketID == 0 {
			return nil, 500
		}

		if err := s.repo.ConvertSeatToTicket(seat.ID, ticketID); err != nil {
			return nil, 500
		}

		row, err := s.repo.GetRow(seat.RowID)
		if err != nil || row == nil {
			return nil, 500
		}

		tickets = append(tickets, domain.Ticket{
			ID:        ticketID,
			Code:      code,
			Name:      req.Name,
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
			Row: domain.SeatRow{
				ID:   row.ID,
				Name: row.Name,
			},
			Seat: seat.Number,
			Show: domain.ShowDetails{
				ID:    show.ID,
				Start: show.Start,
				End:   show.End,
				Concert: domain.ConcertDetails{
					ID:     concert.ID,
					Artist: concert.Artist,
					Location: domain.Location{
						ID:   location.ID,
						Name: location.Name,
					},
				},
			},
		})
	}

	return tickets, 201
}
