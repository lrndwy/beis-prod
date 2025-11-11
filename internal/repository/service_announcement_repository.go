package repository

import (
	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// ServiceAnnouncementRepositoryInterface defines service announcement repository methods
type ServiceAnnouncementRepositoryInterface interface {
	Get() (*models.ServiceAnnouncement, error)
	Update(service *models.ServiceAnnouncement) error
	Create(service *models.ServiceAnnouncement) error
}

// ServiceAnnouncementRepository implements ServiceAnnouncementRepositoryInterface
type ServiceAnnouncementRepository struct {
	db *gorm.DB
}

// NewServiceAnnouncementRepository creates a new service announcement repository
func NewServiceAnnouncementRepository(db *gorm.DB) ServiceAnnouncementRepositoryInterface {
	return &ServiceAnnouncementRepository{db: db}
}

// Get gets the first service announcement record
func (r *ServiceAnnouncementRepository) Get() (*models.ServiceAnnouncement, error) {
	var service models.ServiceAnnouncement
	err := r.db.First(&service).Error
	if err != nil {
		return nil, err
	}
	return &service, nil
}

// Update updates service announcement
func (r *ServiceAnnouncementRepository) Update(service *models.ServiceAnnouncement) error {
	return r.db.Save(service).Error
}

// Create creates initial service announcement record (for seeder)
func (r *ServiceAnnouncementRepository) Create(service *models.ServiceAnnouncement) error {
	return r.db.Create(service).Error
}
