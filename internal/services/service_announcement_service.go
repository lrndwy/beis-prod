package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ ServiceAnnouncement ------------------

// ServiceAnnouncementServiceInterface defines methods for single data Service Announcement
type ServiceAnnouncementServiceInterface interface {
	Get() (*models.ServiceAnnouncement, error)
	Update(payload *models.ServiceAnnouncement) (*models.ServiceAnnouncement, error)
}

type ServiceAnnouncementService struct {
	repo repository.ServiceAnnouncementRepositoryInterface
}

func NewServiceAnnouncementService(repo repository.ServiceAnnouncementRepositoryInterface) ServiceAnnouncementServiceInterface {
	return &ServiceAnnouncementService{repo: repo}
}

func (s *ServiceAnnouncementService) Get() (*models.ServiceAnnouncement, error) {
	return s.repo.Get()
}

func (s *ServiceAnnouncementService) Update(payload *models.ServiceAnnouncement) (*models.ServiceAnnouncement, error) {
	row, err := s.repo.Get()
	if err != nil {
		return nil, err
	}
	if payload.Content != "" {
		row.Content = payload.Content
	}
	if payload.PdfFile != "" {
		row.PdfFile = payload.PdfFile
	}
	row.UpdatedAt = time.Now()
	if err := s.repo.Update(row); err != nil {
		return nil, err
	}
	return row, nil
}
