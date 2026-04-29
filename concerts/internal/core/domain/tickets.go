package domain

type Ticket struct {
	ID        int         `json:"id"`
	Code      string      `json:"code"`
	Name      string      `json:"name"`
	CreatedAt string      `json:"created_at"`
	Row       SeatRow     `json:"row"`
	Seat      int         `json:"seat"`
	Show      ShowDetails `json:"show"`
}

type SeatRow struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type ShowDetails struct {
	ID      int            `json:"id"`
	Start   string         `json:"start"`
	End     string         `json:"end"`
	Concert ConcertDetails `json:"concert"`
}

type ConcertDetails struct {
	ID       int      `json:"id"`
	Artist   string   `json:"artist"`
	Location Location `json:"location"`
}

type BookingTicketsResponse struct {
	Tickets []Ticket `json:"tickets"`
}

type CancelTicketRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type GetTicketsRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
