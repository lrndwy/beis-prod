package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
	"log"
	"time"
)

// Category conversion helpers
func convertCategoryToFull(category string) string {
	switch category {
	case "WNI":
		return "Warga Negara Indonesia"
	case "WNA":
		return "Warga Negara Asing"
	case "Warga Negara Indonesia":
		return "Warga Negara Indonesia" // Already full description
	case "Warga Negara Asing":
		return "Warga Negara Asing" // Already full description
	default:
		return category
	}
}

func convertCategoryToShort(category string) string {
	switch category {
	case "WNI":
		return "WNI" // Already short code
	case "WNA":
		return "WNA" // Already short code
	case "Warga Negara Indonesia":
		return "WNI"
	case "Warga Negara Asing":
		return "WNA"
	default:
		return category
	}
}

// ------------------ PublicService ------------------

// PublicServiceServiceInterface defines public service service methods
type PublicServiceServiceInterface interface {
	CreateService(service *models.PublicService) error
	GetServiceByID(id uint) (*models.PublicService, error)
	GetAllServices(page, limit int, category, search string) ([]*models.PublicService, int64, error)
	UpdateService(service *models.PublicService) error
	DeleteService(id uint) error
	GetPublishedServices(page, limit int, category string) ([]*models.PublicService, int64, error)
	GetAllPublishedServices(category string) ([]*models.PublicService, error)
	GetServiceWithSections(id uint) (*models.PublicService, []*models.PublicServiceSection, error)
	TransformToClientListResponse(services []*models.PublicService) []models.PublicServiceClientListResponse
	TransformToClientDetailResponse(service *models.PublicService, sections []*models.PublicServiceSection) models.PublicServiceClientDetailResponse
	TransformToAdminListResponse(services []*models.PublicService) []models.PublicServiceAdminListResponse
	TransformToAdminDetailResponse(service *models.PublicService, sections []*models.PublicServiceSection) models.PublicServiceAdminDetailResponse
}

// PublicServiceService implements PublicServiceServiceInterface
type PublicServiceService struct {
	repo         repository.PublicServiceRepositoryInterface
	sectionRepo  repository.PublicServiceSectionRepositoryInterface
}

// NewPublicServiceService creates a new public service service
func NewPublicServiceService(repo repository.PublicServiceRepositoryInterface, sectionRepo repository.PublicServiceSectionRepositoryInterface) PublicServiceServiceInterface {
	return &PublicServiceService{
		repo:        repo,
		sectionRepo: sectionRepo,
	}
}

// CreateService creates a new public service
func (s *PublicServiceService) CreateService(service *models.PublicService) error {
	log.Printf("[CreateService] Input service data: Title='%s', Category='%s', SubCategory='%s', IsPublished=%t",
		service.Title, service.Category, service.SubCategory, service.IsPublished)

	service.CreatedAt = time.Now()
	service.UpdatedAt = time.Now()

	// Note: Category conversion is now handled in the handler layer to avoid double conversion
	log.Printf("[CreateService] Final service data before DB insert: Title='%s', Category='%s', SubCategory='%s', IsPublished=%t, Slug='%s'",
		service.Title, service.Category, service.SubCategory, service.IsPublished, service.Slug)

	err := s.repo.Create(service)
	if err != nil {
		log.Printf("[CreateService] ERROR: Database insert failed: %v", err)
		return err
	}

	log.Printf("[CreateService] Successfully created service with ID: %d", service.ID)
	return nil
}

// GetServiceByID gets public service by ID
func (s *PublicServiceService) GetServiceByID(id uint) (*models.PublicService, error) {
	return s.repo.GetByID(id)
}

// GetAllServices gets all public services with filters and pagination
func (s *PublicServiceService) GetAllServices(page, limit int, category, search string) ([]*models.PublicService, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(limit, offset, category, search)
}

// UpdateService updates public service
func (s *PublicServiceService) UpdateService(service *models.PublicService) error {
	service.UpdatedAt = time.Now()

	// Convert category from short code to full description for storage
	service.Category = convertCategoryToFull(service.Category)

	return s.repo.Update(service)
}

// DeleteService deletes public service
func (s *PublicServiceService) DeleteService(id uint) error {
	return s.repo.Delete(id)
}

// GetPublishedServices gets only published services for client
func (s *PublicServiceService) GetPublishedServices(page, limit int, category string) ([]*models.PublicService, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetPublished(limit, offset, category)
}

// GetAllPublishedServices gets all published services without pagination
func (s *PublicServiceService) GetAllPublishedServices(category string) ([]*models.PublicService, error) {
	return s.repo.GetAllPublished(category)
}

// GetServiceWithSections gets service with its sections
func (s *PublicServiceService) GetServiceWithSections(id uint) (*models.PublicService, []*models.PublicServiceSection, error) {
	// Get the service
	service, err := s.repo.GetByID(id)
	if err != nil {
		return nil, nil, err
	}

	// Get sections for this service
	sections, err := s.sectionRepo.GetByParentID(id)
	if err != nil {
		return nil, nil, err
	}

	return service, sections, nil
}

// TransformToClientListResponse transforms public services to client list response format
func (s *PublicServiceService) TransformToClientListResponse(services []*models.PublicService) []models.PublicServiceClientListResponse {
	var responses []models.PublicServiceClientListResponse
	for _, service := range services {
		response := models.PublicServiceClientListResponse{
			ID:          service.ID,
			Title:       service.Title,
			Category:    service.Category,
			SubCategory: service.SubCategory,
		}
		responses = append(responses, response)
	}
	return responses
}

// TransformToClientDetailResponse transforms public service and sections to client detail response format
func (s *PublicServiceService) TransformToClientDetailResponse(service *models.PublicService, sections []*models.PublicServiceSection) models.PublicServiceClientDetailResponse {
	// Transform sections
	var transformedSections []models.PublicServiceSection
	for _, section := range sections {
		transformedSection := models.PublicServiceSection{
			ID:          section.ID,
			ParentID:    section.ParentID,
			Title:       section.Title,
			Description: section.Description,
			OrderIndex:  section.OrderIndex,
			CreatedAt:   section.CreatedAt,
			UpdatedAt:   section.UpdatedAt,
		}
		transformedSections = append(transformedSections, transformedSection)
	}

	response := models.PublicServiceClientDetailResponse{
		ID:          service.ID,
		Title:       service.Title,
		Category:    service.Category,
		SubCategory: service.SubCategory,
		Slug:        service.Slug,
		Sections:    transformedSections,
	}
	return response
}

// TransformToAdminListResponse transforms public services to admin list response format
func (s *PublicServiceService) TransformToAdminListResponse(services []*models.PublicService) []models.PublicServiceAdminListResponse {
	var responses []models.PublicServiceAdminListResponse
	for _, service := range services {
		response := models.PublicServiceAdminListResponse{
			ID:          service.ID,
			Title:       service.Title,
			Category:    service.Category,
			SubCategory: service.SubCategory,
			Slug:        service.Slug,
			IsPublished: service.IsPublished,
			CreatedAt:   service.CreatedAt,
			UpdatedAt:   service.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}

// TransformToAdminDetailResponse transforms public service and sections to admin detail response format
func (s *PublicServiceService) TransformToAdminDetailResponse(service *models.PublicService, sections []*models.PublicServiceSection) models.PublicServiceAdminDetailResponse {
	// Transform sections
	var transformedSections []models.PublicServiceSection
	for _, section := range sections {
		transformedSection := models.PublicServiceSection{
			ID:          section.ID,
			ParentID:    section.ParentID,
			Title:       section.Title,
			Description: section.Description,
			OrderIndex:  section.OrderIndex,
			CreatedAt:   section.CreatedAt,
			UpdatedAt:   section.UpdatedAt,
		}
		transformedSections = append(transformedSections, transformedSection)
	}

	response := models.PublicServiceAdminDetailResponse{
		ID:          service.ID,
		Title:       service.Title,
		Category:    service.Category,
		SubCategory: service.SubCategory,
		Slug:        service.Slug,
		IsPublished: service.IsPublished,
		CreatedAt:   service.CreatedAt,
		UpdatedAt:   service.UpdatedAt,
		Sections:    transformedSections,
	}
	return response
}

// ------------------ PublicServiceSection ------------------

// PublicServiceSectionServiceInterface defines public service section service methods
type PublicServiceSectionServiceInterface interface {
	CreateSection(section *models.PublicServiceSection) error
	GetSectionByID(id uint) (*models.PublicServiceSection, error)
	GetSectionsByParentID(parentID uint) ([]*models.PublicServiceSection, error)
	UpdateSection(section *models.PublicServiceSection) error
	DeleteSection(id uint) error
	TransformToSectionResponse(sections []*models.PublicServiceSection) []models.PublicServiceSectionResponse
}

// PublicServiceSectionService implements PublicServiceSectionServiceInterface
type PublicServiceSectionService struct {
	repo repository.PublicServiceSectionRepositoryInterface
}

// NewPublicServiceSectionService creates a new public service section service
func NewPublicServiceSectionService(repo repository.PublicServiceSectionRepositoryInterface) PublicServiceSectionServiceInterface {
	return &PublicServiceSectionService{
		repo: repo,
	}
}

// CreateSection creates a new public service section
func (s *PublicServiceSectionService) CreateSection(section *models.PublicServiceSection) error {
	section.CreatedAt = time.Now()
	section.UpdatedAt = time.Now()

	return s.repo.Create(section)
}

// GetSectionByID gets public service section by ID
func (s *PublicServiceSectionService) GetSectionByID(id uint) (*models.PublicServiceSection, error) {
	return s.repo.GetByID(id)
}

// GetSectionsByParentID gets all sections for a service
func (s *PublicServiceSectionService) GetSectionsByParentID(parentID uint) ([]*models.PublicServiceSection, error) {
	return s.repo.GetByParentID(parentID)
}

// UpdateSection updates public service section
func (s *PublicServiceSectionService) UpdateSection(section *models.PublicServiceSection) error {
	section.UpdatedAt = time.Now()
	return s.repo.Update(section)
}

// DeleteSection deletes public service section
func (s *PublicServiceSectionService) DeleteSection(id uint) error {
	return s.repo.Delete(id)
}

// TransformToSectionResponse transforms public service sections to response format
func (s *PublicServiceSectionService) TransformToSectionResponse(sections []*models.PublicServiceSection) []models.PublicServiceSectionResponse {
	var responses []models.PublicServiceSectionResponse
	for _, section := range sections {
		response := models.PublicServiceSectionResponse{
			ID:          section.ID,
			ParentID:    section.ParentID,
			Title:       section.Title,
			Description: section.Description,
			OrderIndex:  section.OrderIndex,
			CreatedAt:   section.CreatedAt,
			UpdatedAt:   section.UpdatedAt,
		}
		responses = append(responses, response)
	}
	return responses
}
