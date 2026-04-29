package concerts

import (
	"github.com/Hizeshi/Concerts/internal/core/domain"
	"github.com/Hizeshi/Concerts/internal/core/logger"
	supabase "github.com/nedpals/supabase-go"
)

type Repository struct {
	client *supabase.Client
}

func NewRepository(client *supabase.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) GetAllConcerts() ([]domain.ConcertResponse, error) {
	var results []domain.ConcertResponse
	err := r.client.DB.From("concerts").
		Select("id,artist,location:locations(id,name),shows(id,start,end)").
		Execute(&results)
	if err != nil {
		logger.Error("GetAllConcerts database error", "error", err)
	}
	return results, err
}

func (r *Repository) GetConcertByID(id string) (*domain.ConcertResponse, error) {
	var results []domain.ConcertResponse
	err := r.client.DB.From("concerts").
		Select("id,artist,location:locations(id,name),shows(id,start,end)").
		Eq("id", id).
		Execute(&results)
	if err != nil {
		logger.Error("GetConcertByID database error", "id", id, "error", err)
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	return &results[0], nil
}