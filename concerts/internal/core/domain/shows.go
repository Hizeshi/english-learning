package domain

// Seats and Rows

type SeatingResponse struct {
	Rows []Row `json:"rows"`
}

type Row struct {
	ID    int   `json:"id"`
	Name  string `json:"name"`
	Seats Seats  `json:"seats"`
}

type Seats struct {
	Total       int   `json:"total"`
	Unavailable []int `json:"unavailable"`
}

// Reservations

type ReservationRequest struct {
	ReservationToken string       `json:"reservation_token,omitempty"`
	Reservations     []SeatParams `json:"reservations"`
	Duration         int          `json:"duration,omitempty"` 
}

type SeatParams struct {
	Row  int `json:"row"`
	Seat int `json:"seat"`
}

type ReservationResponse struct {
	Reserved         bool   `json:"reserved"`
	ReservationToken string `json:"reservation_token"`
	ReservedUntil    string `json:"reserved_until"`
}

// Bookings

type BookingRequest struct {
	ReservationToken string `json:"reservation_token"`
	Name             string `json:"name"`
	Address          string `json:"address"`
	City             string `json:"city"`
	Zip              string `json:"zip"`
	Country          string `json:"country"`
}
