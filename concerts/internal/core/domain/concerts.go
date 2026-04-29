package domain

type Location struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type ShowSummary struct {
	ID    int    `json:"id"`
	Start string `json:"start"`
	End   string `json:"end"`
}

type ConcertResponse struct {
	ID       int           `json:"id"`
	Artist   string        `json:"artist"`
	Location Location      `json:"location"`
	Shows    []ShowSummary `json:"shows"`
}

type ConcertsListResponse struct {
	Concerts []ConcertResponse `json:"concerts"`
}