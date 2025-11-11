package services

import (
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/repository"
)

// ------------------ SocialAccount ------------------

// SocialAccountServiceInterface defines social account service methods
type SocialAccountServiceInterface interface {
	GetSocialAccounts() ([]*models.SocialAccount, error)
	GetAccounts() ([]*models.SocialAccount, error)
	GetSocialAccountByID(id uint) (*models.SocialAccount, error)
	UpdateSocialAccount(account *models.SocialAccount) error
}

// SocialAccountService implements SocialAccountServiceInterface
type SocialAccountService struct {
	socialAccountRepo repository.SocialAccountRepositoryInterface
}

// NewSocialAccountService creates a new social account service
func NewSocialAccountService(socialAccountRepo repository.SocialAccountRepositoryInterface) SocialAccountServiceInterface {
	return &SocialAccountService{
		socialAccountRepo: socialAccountRepo,
	}
}

// GetSocialAccounts gets all social accounts
func (s *SocialAccountService) GetSocialAccounts() ([]*models.SocialAccount, error) {
	return s.socialAccountRepo.GetAll()
}

// GetAccounts gets all social accounts (alias for GetSocialAccounts)
func (s *SocialAccountService) GetAccounts() ([]*models.SocialAccount, error) {
	return s.socialAccountRepo.GetAll()
}

// GetSocialAccountByID gets social account by ID
func (s *SocialAccountService) GetSocialAccountByID(id uint) (*models.SocialAccount, error) {
	return s.socialAccountRepo.GetByID(id)
}

// UpdateSocialAccount updates social account
func (s *SocialAccountService) UpdateSocialAccount(account *models.SocialAccount) error {
	return s.socialAccountRepo.Update(account)
}
