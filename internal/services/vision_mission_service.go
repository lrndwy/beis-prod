package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ VisionMission ------------------

// VisionMissionServiceInterface defines vision mission service methods
type VisionMissionServiceInterface interface {
	GetVisionMission() (*models.VisionMission, error)
	UpdateVisionMission(vision, mission, motto, servicePromise, image string) (*models.VisionMission, error)
}

// VisionMissionService implements VisionMissionServiceInterface
type VisionMissionService struct {
	repo repository.VisionMissionRepositoryInterface
}

// NewVisionMissionService creates a new vision mission service
func NewVisionMissionService(repo repository.VisionMissionRepositoryInterface) VisionMissionServiceInterface {
	return &VisionMissionService{repo: repo}
}

// GetVisionMission gets vision mission
func (s *VisionMissionService) GetVisionMission() (*models.VisionMission, error) {
	return s.repo.Get()
}

// UpdateVisionMission updates vision mission
func (s *VisionMissionService) UpdateVisionMission(vision, mission, motto, servicePromise, image string) (*models.VisionMission, error) {
	// Get existing mission
	existingMission, err := s.repo.Get()
	if err != nil {
		return nil, err
	}

	// Update fields
	existingMission.Vision = vision
	existingMission.Mission = mission
	existingMission.Motto = motto
	existingMission.ServicePromise = servicePromise
	if image != "" {
		existingMission.Image = image
	}
	existingMission.UpdatedAt = time.Now()

	// Save changes
	if err := s.repo.Update(existingMission); err != nil {
		return nil, err
	}

	return existingMission, nil
}
