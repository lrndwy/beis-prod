package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"time"
)

// ------------------ WorkingArea ------------------

// WorkingAreaServiceInterface defines working area service methods
type WorkingAreaServiceInterface interface {
	GetWorkingArea() (*models.WorkingArea, error)
	UpdateWorkingArea(firstContent, secondContent, thirdContent, fourthContent, fifthContent, imageContent string) (*models.WorkingArea, error)
}

// WorkingAreaService implements WorkingAreaServiceInterface
type WorkingAreaService struct {
	repo repository.WorkingAreaRepositoryInterface
}

// NewWorkingAreaService creates a new working area service
func NewWorkingAreaService(repo repository.WorkingAreaRepositoryInterface) WorkingAreaServiceInterface {
	return &WorkingAreaService{repo: repo}
}

// GetWorkingArea gets working area
func (s *WorkingAreaService) GetWorkingArea() (*models.WorkingArea, error) {
	return s.repo.Get()
}

// UpdateWorkingArea updates working area
func (s *WorkingAreaService) UpdateWorkingArea(firstContent, secondContent, thirdContent, fourthContent, fifthContent, imageContent string) (*models.WorkingArea, error) {
	// Get existing area
	existingArea, err := s.repo.Get()
	if err != nil {
		return nil, err
	}

	// Update fields
	existingArea.FirstContent = firstContent
	existingArea.SecondContent = secondContent
	existingArea.ThirdContent = thirdContent
	existingArea.FourthContent = fourthContent
	existingArea.FifthContent = fifthContent
	existingArea.ImageContent = imageContent
	existingArea.UpdatedAt = time.Now()

	// Save changes
	if err := s.repo.Update(existingArea); err != nil {
		return nil, err
	}

	return existingArea, nil
}
