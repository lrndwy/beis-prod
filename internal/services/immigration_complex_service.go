package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ ImmigrationComplex ------------------

// ImmigrationComplexServiceInterface defines methods for single data Immigration Complex
type ImmigrationComplexServiceInterface interface {
	Get() (*models.ImmigrationComplex, error)
	Update(payload *models.ImmigrationComplex) (*models.ImmigrationComplex, error)
}

type ImmigrationComplexService struct {
	repo repository.ImmigrationComplexRepositoryInterface
}

func NewImmigrationComplexService(repo repository.ImmigrationComplexRepositoryInterface) ImmigrationComplexServiceInterface {
	return &ImmigrationComplexService{repo: repo}
}

func (s *ImmigrationComplexService) Get() (*models.ImmigrationComplex, error) {
	return s.repo.Get()
}

func (s *ImmigrationComplexService) Update(payload *models.ImmigrationComplex) (*models.ImmigrationComplex, error) {
	row, err := s.repo.Get()
	if err != nil {
		return nil, err
	}
	if payload.Filled != 0 {
		row.Filled = payload.Filled
	}
	if payload.Empty != 0 {
		row.Empty = payload.Empty
	}
	row.UpdatedAt = time.Now()
	if err := s.repo.Update(row); err != nil {
		return nil, err
	}
	return row, nil
}
