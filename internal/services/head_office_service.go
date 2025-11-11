package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ HeadOffice ------------------

// HeadOfficeServiceInterface defines CRUD methods for head_office
type HeadOfficeServiceInterface interface {
	GetAll() ([]*models.HeadOffice, error)
	Create(req *models.HeadOfficeRequest) (*models.HeadOffice, error)
	Update(id uint, req *models.HeadOfficeRequest) (*models.HeadOffice, error)
	Delete(id uint) error
}

type HeadOfficeService struct {
	repo repository.HeadOfficeRepositoryInterface
}

func NewHeadOfficeService(repo repository.HeadOfficeRepositoryInterface) HeadOfficeServiceInterface {
	return &HeadOfficeService{repo: repo}
}

func (s *HeadOfficeService) GetAll() ([]*models.HeadOffice, error) {
	return s.repo.GetAll()
}

func (s *HeadOfficeService) Create(req *models.HeadOfficeRequest) (*models.HeadOffice, error) {
	row := &models.HeadOffice{Year: req.Year, HeadName: req.HeadName, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.repo.Create(row); err != nil {
		return nil, err
	}
	return row, nil
}

func (s *HeadOfficeService) Update(id uint, req *models.HeadOfficeRequest) (*models.HeadOffice, error) {
	payload := &models.HeadOffice{Year: req.Year, HeadName: req.HeadName}
	return s.repo.Update(id, payload)
}

func (s *HeadOfficeService) Delete(id uint) error { return s.repo.Delete(id) }
