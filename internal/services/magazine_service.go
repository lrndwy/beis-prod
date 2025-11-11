package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ Magazine ------------------

// MagazineServiceInterface defines magazine service methods
type MagazineServiceInterface interface {
	GetAllMagazines(page, limit int, year int, edition string) ([]*models.Magazine, int64, error)
	GetMagazineByID(id uint) (*models.Magazine, error)
	TransformToClientResponse(magazines []*models.Magazine) []models.MagazineResponse
	TransformToDetailResponse(magazine *models.Magazine) models.MagazineDetailResponse
}

// MagazineService implements MagazineServiceInterface
type MagazineService struct {
	repo repository.MagazineRepositoryInterface
}

// NewMagazineService creates a new magazine service
func NewMagazineService(repo repository.MagazineRepositoryInterface) MagazineServiceInterface {
	return &MagazineService{repo: repo}
}

// GetAllMagazines gets all magazines with pagination and filters
func (s *MagazineService) GetAllMagazines(page, limit int, year int, edition string) ([]*models.Magazine, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(limit, offset, year, edition)
}

// GetMagazineByID gets magazine by ID
func (s *MagazineService) GetMagazineByID(id uint) (*models.Magazine, error) {
	return s.repo.GetByID(id)
}

// TransformToClientResponse transforms magazines to client response format
func (s *MagazineService) TransformToClientResponse(magazines []*models.Magazine) []models.MagazineResponse {
	var responses []models.MagazineResponse
	for _, magazine := range magazines {
		response := models.MagazineResponse{
			ID:          magazine.ID,
			Title:       magazine.Title,
			Slug:        magazine.Slug,
			Year:        magazine.Year,
			Edition:     magazine.Edition,
			CoverURL:    magazine.CoverURL,
			ContentURL:  magazine.ContentURL,
			CreatedDate: magazine.CreatedDate,
		}
		responses = append(responses, response)
	}
	return responses
}

// TransformToDetailResponse transforms magazine to detail response format
func (s *MagazineService) TransformToDetailResponse(magazine *models.Magazine) models.MagazineDetailResponse {
	return models.MagazineDetailResponse{
		ID:          magazine.ID,
		Title:       magazine.Title,
		Slug:        magazine.Slug,
		Year:        magazine.Year,
		Edition:     magazine.Edition,
		CoverName:   magazine.CoverName,
		CoverPath:   magazine.CoverPath,
		CoverURL:    magazine.CoverURL,
		ContentName: magazine.ContentName,
		ContentPath: magazine.ContentPath,
		ContentURL:  magazine.ContentURL,
		CreatedDate: magazine.CreatedDate,
		CreatedBy:   magazine.CreatedBy,
		UpdatedDate: magazine.UpdatedDate,
		UpdatedBy:   magazine.UpdatedBy,
	}
}
