package shows

import (
	"fmt"
	"time"

	"github.com/Hizeshi/Concerts/internal/core/logger"
	supabase "github.com/nedpals/supabase-go"
)

type Repository struct {
	client *supabase.Client
}

func NewRepository(client *supabase.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) ShowExists(concertID, showID string) (bool, error) {
	var results []map[string]interface{}
	err := r.client.DB.From("shows").
		Select("id").
		Eq("id", showID).
		Eq("concert_id", concertID).
		Execute(&results)
	if err != nil {
		logger.Error("ShowExists error", "error", err)
		return false, err
	}
	return len(results) > 0, nil
}

type dbRow struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (r *Repository) GetRowsByShow(showID string) ([]dbRow, error) {
	var results []dbRow
	err := r.client.DB.From("location_seat_rows").
		Select("id,name").
		Eq("show_id", showID).
		Execute(&results)
	if err != nil {
		logger.Error("GetRowsByShow error", "showID", showID, "error", err)
	}
	return results, err
}

type dbSeat struct {
	ID            int  `json:"id"`
	Number        int  `json:"number"`
	ReservationID *int `json:"reservation_id"`
	TicketID      *int `json:"ticket_id"`
}

func (r *Repository) GetSeatsByRow(rowID int) ([]dbSeat, error) {
	var results []dbSeat
	err := r.client.DB.From("location_seats").
		Select("id,number,reservation_id,ticket_id").
		Eq("location_seat_row_id", fmt.Sprintf("%d", rowID)).
		Execute(&results)
	if err != nil {
		logger.Error("GetSeatsByRow error", "rowID", rowID, "error", err)
	}
	return results, err
}

type dbReservation struct {
	ID        int    `json:"id"`
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

func (r *Repository) GetReservationByToken(token string) (*dbReservation, error) {
	var results []dbReservation
	err := r.client.DB.From("reservations").
		Select("id,token,expires_at").
		Eq("token", token).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

func (r *Repository) GetReservationByIDDirect(id int) (*dbReservation, error) {
	var results []dbReservation
	err := r.client.DB.From("reservations").
		Select("id,token,expires_at").
		Eq("id", fmt.Sprintf("%d", id)).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

func (r *Repository) CreateReservation(token string, expiresAt time.Time) (int, error) {
	type insertReservation struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	var results []dbReservation
	err := r.client.DB.From("reservations").
		Insert(insertReservation{Token: token, ExpiresAt: expiresAt}).
		Execute(&results)
	if err != nil {
		return 0, err
	}
	if len(results) == 0 {
		return 0, nil
	}
	return results[0].ID, nil
}

func (r *Repository) UpdateReservationExpiry(reservationID int, expiresAt time.Time) error {
	type updateData struct {
		ExpiresAt time.Time `json:"expires_at"`
	}
	var results []dbReservation
	return r.client.DB.From("reservations").
		Update(updateData{ExpiresAt: expiresAt}).
		Eq("id", fmt.Sprintf("%d", reservationID)).
		Execute(&results)
}

func (r *Repository) ClearSeatsByReservation(reservationID int) error {
	type updateData struct {
		ReservationID *int `json:"reservation_id"`
	}
	var nothing []map[string]interface{}
	return r.client.DB.From("location_seats").
		Update(updateData{ReservationID: nil}).
		Eq("reservation_id", fmt.Sprintf("%d", reservationID)).
		Execute(&nothing)
}

type dbSeatFull struct {
	ID     int `json:"id"`
	Number int `json:"number"`
	RowID  int `json:"location_seat_row_id"`
}

func (r *Repository) FindSeatID(rowID, seatNumber int, showID string) (int, error) {
	var rowCheck []map[string]interface{}
	err := r.client.DB.From("location_seat_rows").
		Select("id").
		Eq("id", fmt.Sprintf("%d", rowID)).
		Eq("show_id", showID).
		Execute(&rowCheck)
	if err != nil {
		return 0, err
	}
	if len(rowCheck) == 0 {
		return 0, nil
	}

	var seats []dbSeat
	err = r.client.DB.From("location_seats").
		Select("id,number").
		Eq("location_seat_row_id", fmt.Sprintf("%d", rowID)).
		Eq("number", fmt.Sprintf("%d", seatNumber)).
		Execute(&seats)
	if err != nil {
		return 0, err
	}
	if len(seats) == 0 {
		return 0, nil
	}
	return seats[0].ID, nil
}
func (r *Repository) ReserveSeat(seatID, reservationID int) (bool, error) {
	type updateData struct {
		ReservationID int `json:"reservation_id"`
	}
	var checkResult []dbSeat
	err := r.client.DB.From("location_seats").
		Select("id,reservation_id,ticket_id").
		Eq("id", fmt.Sprintf("%d", seatID)).
		Execute(&checkResult)
	if err != nil {
		return false, err
	}
	if len(checkResult) == 0 {
		return false, nil
	}
	seat := checkResult[0]
	if seat.ReservationID != nil || seat.TicketID != nil {
		return false, nil
	}

	var results []map[string]interface{}
	err = r.client.DB.From("location_seats").
		Update(updateData{ReservationID: reservationID}).
		Eq("id", fmt.Sprintf("%d", seatID)).
		Execute(&results)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *Repository) GetReservedSeatsByReservation(reservationID int, showID string) ([]dbSeatFull, error) {
	var results []dbSeatFull
	err := r.client.DB.From("location_seats").
		Select("id,number,location_seat_row_id").
		Eq("reservation_id", fmt.Sprintf("%d", reservationID)).
		Execute(&results)
	return results, err
}

type dbBooking struct {
	ID int `json:"id"`
}

func (r *Repository) CreateBooking(name, address, city, zip, country string) (int, error) {
	type insertBooking struct {
		Name    string `json:"name"`
		Address string `json:"address"`
		City    string `json:"city"`
		Zip     string `json:"zip"`
		Country string `json:"country"`
	}
	var results []dbBooking
	err := r.client.DB.From("bookings").
		Insert(insertBooking{Name: name, Address: address, City: city, Zip: zip, Country: country}).
		Execute(&results)
	if err != nil {
		return 0, err
	}
	if len(results) == 0 {
		return 0, nil
	}
	return results[0].ID, nil
}

type dbTicketInserted struct {
	ID   int    `json:"id"`
	Code string `json:"code"`
}

func (r *Repository) CreateTicket(code string, bookingID int) (int, error) {
	type insertTicket struct {
		Code      string `json:"code"`
		BookingID int    `json:"booking_id"`
	}
	var results []dbTicketInserted
	err := r.client.DB.From("tickets").
		Insert(insertTicket{Code: code, BookingID: bookingID}).
		Execute(&results)
	if err != nil {
		return 0, err
	}
	if len(results) == 0 {
		return 0, nil
	}
	return results[0].ID, nil
}

func (r *Repository) ConvertSeatToTicket(seatID, ticketID int) error {
	type updateData struct {
		TicketID      int  `json:"ticket_id"`
		ReservationID *int `json:"reservation_id"`
	}
	var nothing []map[string]interface{}
	return r.client.DB.From("location_seats").
		Update(updateData{TicketID: ticketID, ReservationID: nil}).
		Eq("id", fmt.Sprintf("%d", seatID)).
		Execute(&nothing)
}

type dbShowForTicket struct {
	ID        int    `json:"id"`
	Start     string `json:"start"`
	End       string `json:"end"`
	ConcertID int    `json:"concert_id"`
}

func (r *Repository) GetShow(showID string) (*dbShowForTicket, error) {
	var results []dbShowForTicket
	err := r.client.DB.From("shows").
		Select("id,start,end,concert_id").
		Eq("id", showID).
		Execute(&results)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}

type dbConcertForTicket struct {
	ID         int    `json:"id"`
	Artist     string `json:"artist"`
	LocationID int    `json:"location_id"`
}

func (r *Repository) GetConcert(concertID int) (*dbConcertForTicket, error) {
	var results []dbConcertForTicket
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

func (r *Repository) GetLocation(locationID int) (*dbLocation, error) {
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

type dbRowName struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (r *Repository) GetRow(rowID int) (*dbRowName, error) {
	var results []dbRowName
	err := r.client.DB.From("location_seat_rows").
		Select("id,name").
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
