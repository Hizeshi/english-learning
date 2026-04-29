package tickets

import (
	"fmt"

	supabase "github.com/nedpals/supabase-go"
)

type Repository struct {
	client *supabase.Client
}

func NewRepository(client *supabase.Client) *Repository {
	return &Repository{client: client}
}

type dbTicket struct {
	ID        int    `json:"id"`
	Code      string `json:"code"`
	BookingID int    `json:"booking_id"`
	CreatedAt string `json:"created_at"`
}

type dbBooking struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	City    string `json:"city"`
	Zip     string `json:"zip"`
	Country string `json:"country"`
}

func (r *Repository) GetTicketByCode(code string) (*dbTicket, error) {
	var results []dbTicket
	err := r.client.DB.From("tickets").
		Select("id,code,booking_id,created_at").
		Eq("code", code).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}


func (r *Repository) GetBookingByID(bookingID int) (*dbBooking, error) {
	var results []dbBooking
	err := r.client.DB.From("bookings").
		Select("id,name,address,city,zip,country").
		Eq("id", fmt.Sprintf("%d", bookingID)).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

func (r *Repository) GetTicketsByBookingID(bookingID int) ([]dbTicket, error) {
	var results []dbTicket
	err := r.client.DB.From("tickets").
		Select("id,code,booking_id,created_at").
		Eq("booking_id", fmt.Sprintf("%d", bookingID)).
		Execute(&results)
	return results, err
}

func (r *Repository) GetTicketByID(ticketID string) (*dbTicket, error) {
	var results []dbTicket
	err := r.client.DB.From("tickets").
		Select("id,code,booking_id,created_at").
		Eq("id", ticketID).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

func (r *Repository) DeleteTicket(ticketID string) error {
	var nothing []map[string]interface{}
	return r.client.DB.From("tickets").
		Delete().
		Eq("id", ticketID).
		Execute(&nothing)
}

func (r *Repository) FreeSeatByTicket(ticketID string) error {
	type updateData struct {
		TicketID *int `json:"ticket_id"`
	}
	var nothing []map[string]interface{}
	return r.client.DB.From("location_seats").
		Update(updateData{TicketID: nil}).
		Eq("ticket_id", ticketID).
		Execute(&nothing)
}

type dbSeatInfo struct {
	ID                int `json:"id"`
	Number            int `json:"number"`
	LocationSeatRowID int `json:"location_seat_row_id"`
}

func (r *Repository) GetSeatByTicketID(ticketID int) (*dbSeatInfo, error) {
	var results []dbSeatInfo
	err := r.client.DB.From("location_seats").
		Select("id,number,location_seat_row_id").
		Eq("ticket_id", fmt.Sprintf("%d", ticketID)).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

type dbRowInfo struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	ShowID    int    `json:"show_id"`
}

func (r *Repository) GetRowByID(rowID int) (*dbRowInfo, error) {
	var results []dbRowInfo
	err := r.client.DB.From("location_seat_rows").
		Select("id,name,show_id").
		Eq("id", fmt.Sprintf("%d", rowID)).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

type dbShow struct {
	ID        int    `json:"id"`
	Start     string `json:"start"`
	End       string `json:"end"`
	ConcertID int    `json:"concert_id"`
}

func (r *Repository) GetShowByID(showID int) (*dbShow, error) {
	var results []dbShow
	err := r.client.DB.From("shows").
		Select("id,start,end,concert_id").
		Eq("id", fmt.Sprintf("%d", showID)).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

type dbConcert struct {
	ID         int    `json:"id"`
	Artist     string `json:"artist"`
	LocationID int    `json:"location_id"`
}

func (r *Repository) GetConcertByID(concertID int) (*dbConcert, error) {
	var results []dbConcert
	err := r.client.DB.From("concerts").
		Select("id,artist,location_id").
		Eq("id", fmt.Sprintf("%d", concertID)).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

type dbLocation struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (r *Repository) GetLocationByID(locationID int) (*dbLocation, error) {
	var results []dbLocation
	err := r.client.DB.From("locations").
		Select("id,name").
		Eq("id", fmt.Sprintf("%d", locationID)).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}
