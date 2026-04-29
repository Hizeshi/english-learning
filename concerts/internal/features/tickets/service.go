package tickets

import (

	"github.com/Hizeshi/Concerts/internal/core/domain"
)


type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) buildTicket(t dbTicket, bookingName string) (*domain.Ticket, error) {
	seatInfo, err := s.repo.GetSeatByTicketID(t.ID)
	if err != nil || seatInfo == nil {
		return nil, err
	}

	row, err := s.repo.GetRowByID(seatInfo.LocationSeatRowID)
	if err != nil || row == nil {
		return nil, err
	}

	show, err := s.repo.GetShowByID(row.ShowID)
	if err != nil || show == nil {
		return nil, err
	}

	concert, err := s.repo.GetConcertByID(show.ConcertID)
	if err != nil || concert == nil {
		return nil, err
	}

	location, err := s.repo.GetLocationByID(concert.LocationID)
	if err != nil || location == nil {
		return nil, err
	}

	createdAt := t.CreatedAt

	return &domain.Ticket{
		ID:        t.ID,
		Code:      t.Code,
		Name:      bookingName,
		CreatedAt: createdAt,
		Row: domain.SeatRow{
			ID:   row.ID,
			Name: row.Name,
		},
		Seat: seatInfo.Number,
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
	}, nil
}

func (s *Service) GetTicketsByCodeAndName(code, name string) ([]domain.Ticket, bool, error) {
	ticket, err := s.repo.GetTicketByCode(code)
	if err != nil {
		return nil, false, err
	}
	if ticket == nil {
		return nil, false, nil
	}

	booking, err := s.repo.GetBookingByID(ticket.BookingID)
	if err != nil || booking == nil {
		return nil, false, err
	}
	if booking.Name != name {
		return nil, false, nil 
	}

	rawTickets, err := s.repo.GetTicketsByBookingID(booking.ID)
	if err != nil {
		return nil, false, err
	}

	var result []domain.Ticket
	for _, t := range rawTickets {
		domainTicket, err := s.buildTicket(t, booking.Name)
		if err != nil || domainTicket == nil {
			continue
		}
		result = append(result, *domainTicket)
	}

	return result, true, nil
}

func (s *Service) CancelTicket(ticketID string, code, name string) (bool, bool, error) {
	ticket, err := s.repo.GetTicketByID(ticketID)
	if err != nil {
		return false, false, err
	}
	if ticket == nil {
		return false, true, nil 
	}

	booking, err := s.repo.GetBookingByID(ticket.BookingID)
	if err != nil || booking == nil {
		return false, false, err
	}
	if ticket.Code != code || booking.Name != name {
		return false, false, nil
	}

	if err := s.repo.FreeSeatByTicket(ticketID); err != nil {
		return false, false, err
	}

	if err := s.repo.DeleteTicket(ticketID); err != nil {
		return false, false, err
	}

	return true, false, nil
}
