package concerts

import (
	"github.com/Hizeshi/Concerts/internal/core/domain"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetConcertsList() ([]domain.ConcertResponse, error) {
	return s.repo.GetAllConcerts()
}

func (s *Service) GetConcertByID(id string) (*domain.ConcertResponse, error) {
	return s.repo.GetConcertByID(id)
}