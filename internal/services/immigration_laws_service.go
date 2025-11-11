package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ ImmigrationLaws ------------------

// ImmigrationLawsServiceInterface defines immigration laws service methods
type ImmigrationLawsServiceInterface interface {
	CreateLaw(law *models.ImmigrationLaws) error
	GetLawByID(id uint) (*models.ImmigrationLaws, error)
	GetAllLaws(page, limit int, chapterID uint) ([]*models.ImmigrationLaws, int64, error)
	UpdateLaw(law *models.ImmigrationLaws) error
	DeleteLaw(id uint) error
	TransformToClientResponse(laws []*models.ImmigrationLaws) []models.ImmigrationLawsResponse
	TransformToAdminResponse(laws []*models.ImmigrationLaws) []models.ImmigrationLawsAdminResponse
}

// ImmigrationLawsService implements ImmigrationLawsServiceInterface
type ImmigrationLawsService struct {
	repo repository.ImmigrationLawsRepositoryInterface
}

// NewImmigrationLawsService creates a new immigration laws service
func NewImmigrationLawsService(repo repository.ImmigrationLawsRepositoryInterface) ImmigrationLawsServiceInterface {
	return &ImmigrationLawsService{repo: repo}
}

// CreateLaw creates a new immigration law
func (s *ImmigrationLawsService) CreateLaw(law *models.ImmigrationLaws) error {
	return s.repo.Create(law)
}

// GetLawByID gets immigration law by ID
func (s *ImmigrationLawsService) GetLawByID(id uint) (*models.ImmigrationLaws, error) {
	return s.repo.GetByID(id)
}

// GetAllLaws gets all immigration laws with pagination and chapter filter
func (s *ImmigrationLawsService) GetAllLaws(page, limit int, chapterID uint) ([]*models.ImmigrationLaws, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(limit, offset, chapterID)
}

// UpdateLaw updates immigration law
func (s *ImmigrationLawsService) UpdateLaw(law *models.ImmigrationLaws) error {
	return s.repo.Update(law)
}

// DeleteLaw deletes immigration law
func (s *ImmigrationLawsService) DeleteLaw(id uint) error {
	return s.repo.Delete(id)
}

// TransformToClientResponse transforms immigration laws to client response format
func (s *ImmigrationLawsService) TransformToClientResponse(laws []*models.ImmigrationLaws) []models.ImmigrationLawsResponse {
	var responses []models.ImmigrationLawsResponse
	for _, law := range laws {
		// Filter out is_active field for client response
		var clientArticles []models.Article
		for _, article := range law.Articles {
			clientArticle := models.Article{
				ID:      article.ID,
				Title:   article.Title,
				Content: article.Content,
				// IsActive is omitted for client response
			}
			clientArticles = append(clientArticles, clientArticle)
		}

		response := models.ImmigrationLawsResponse{
			ID:                       law.ID,
			ImmigrationLawsChapterID: law.ImmigrationLawsChapterID,
			Title:                    law.Title,
			Articles:                 clientArticles,
			CreatedAt:                law.CreatedAt,
			UpdatedAt:                law.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}

// TransformToAdminResponse transforms immigration laws to admin response format
func (s *ImmigrationLawsService) TransformToAdminResponse(laws []*models.ImmigrationLaws) []models.ImmigrationLawsAdminResponse {
	var responses []models.ImmigrationLawsAdminResponse
	for _, law := range laws {
		response := models.ImmigrationLawsAdminResponse{
			ID:                       law.ID,
			ImmigrationLawsChapterID: law.ImmigrationLawsChapterID,
			Title:                    law.Title,
			Articles:                 law.Articles, // Include is_active field for admin response
			CreatedAt:                law.CreatedAt,
			UpdatedAt:                law.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}
