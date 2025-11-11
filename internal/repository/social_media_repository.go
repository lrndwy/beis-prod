package repository

import (
	"time"

	"gorm.io/gorm"

	"backend-go-chi/internal/models"
)

// SocialAccountRepositoryInterface defines social account repository methods
type SocialAccountRepositoryInterface interface {
	GetAll() ([]*models.SocialAccount, error)
	GetByID(id uint) (*models.SocialAccount, error)
	Update(account *models.SocialAccount) error
}

// SocialAccountRepository implements SocialAccountRepositoryInterface
type SocialAccountRepository struct {
	db *gorm.DB
}

// NewSocialAccountRepository creates a new social account repository
func NewSocialAccountRepository(db *gorm.DB) SocialAccountRepositoryInterface {
	return &SocialAccountRepository{db: db}
}

// GetAll gets all social accounts
func (r *SocialAccountRepository) GetAll() ([]*models.SocialAccount, error) {
	var accounts []*models.SocialAccount
	err := r.db.Find(&accounts).Error
	return accounts, err
}

// GetByID gets social account by ID
func (r *SocialAccountRepository) GetByID(id uint) (*models.SocialAccount, error) {
	var account models.SocialAccount
	err := r.db.Where("id = ?", id).First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

// Update updates social account
func (r *SocialAccountRepository) Update(account *models.SocialAccount) error {
	return r.db.Save(account).Error
}

// SocialPostRepositoryInterface defines social post repository methods
type SocialPostRepositoryInterface interface {
	Create(post *models.SocialPost) error
	GetByID(id uint) (*models.SocialPost, error)
	GetInstagramPosts(limit, offset int) ([]*models.SocialPost, int64, error)
	GetTwitterPosts(limit, offset int) ([]*models.SocialPost, int64, error)
	GetFacebookPosts(limit, offset int) ([]*models.SocialPost, int64, error)
	GetTikTokPosts(limit, offset int) ([]*models.SocialPost, int64, error)
	Update(post *models.SocialPost) error
	DeleteOldPosts(platform string, days int) error
	GetAllSocialPosts() ([]*models.SocialPost, error)
}

// SocialPostRepository implements SocialPostRepositoryInterface
type SocialPostRepository struct {
	db *gorm.DB
}

// NewSocialPostRepository creates a new social post repository
func NewSocialPostRepository(db *gorm.DB) SocialPostRepositoryInterface {
	return &SocialPostRepository{db: db}
}

// Create creates a new social post
func (r *SocialPostRepository) Create(post *models.SocialPost) error {
	return r.db.Create(post).Error
}

// GetByID gets social post by ID
func (r *SocialPostRepository) GetByID(id uint) (*models.SocialPost, error) {
	var post models.SocialPost
	err := r.db.Preload("SocialAccount").Where("id = ?", id).First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

// GetInstagramPosts gets Instagram posts with pagination
func (r *SocialPostRepository) GetInstagramPosts(limit, offset int) ([]*models.SocialPost, int64, error) {
	var posts []*models.SocialPost
	var total int64

	// Count Instagram posts through join with social_accounts
	if err := r.db.Model(&models.SocialPost{}).
		Joins("JOIN social_accounts ON social_posts.social_accounts_id = social_accounts.id").
		Where("social_accounts.provider = ?", "instagram").
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get Instagram posts with account information
	err := r.db.Preload("SocialAccount").
		Joins("JOIN social_accounts ON social_posts.social_accounts_id = social_accounts.id").
		Where("social_accounts.provider = ?", "instagram").
		Order("social_posts.updated_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error

	return posts, total, err
}

// GetTwitterPosts gets Twitter posts with pagination
func (r *SocialPostRepository) GetTwitterPosts(limit, offset int) ([]*models.SocialPost, int64, error) {
	var posts []*models.SocialPost
	var total int64

	// Count Twitter posts through join with social_accounts
	if err := r.db.Model(&models.SocialPost{}).
		Joins("JOIN social_accounts ON social_posts.social_accounts_id = social_accounts.id").
		Where("social_accounts.provider = ?", "twitter").
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get Twitter posts with account information
	err := r.db.Preload("SocialAccount").
		Joins("JOIN social_accounts ON social_posts.social_accounts_id = social_accounts.id").
		Where("social_accounts.provider = ?", "twitter").
		Order("social_posts.updated_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error

	return posts, total, err
}

// GetFacebookPosts gets Facebook posts with pagination
func (r *SocialPostRepository) GetFacebookPosts(limit, offset int) ([]*models.SocialPost, int64, error) {
	var posts []*models.SocialPost
	var total int64

	// Count Facebook posts through join with social_accounts
	if err := r.db.Model(&models.SocialPost{}).
		Joins("JOIN social_accounts ON social_posts.social_accounts_id = social_accounts.id").
		Where("social_accounts.provider = ?", "facebook").
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get Facebook posts with account information
	err := r.db.Preload("SocialAccount").
		Joins("JOIN social_accounts ON social_posts.social_accounts_id = social_accounts.id").
		Where("social_accounts.provider = ?", "facebook").
		Order("social_posts.updated_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error

	return posts, total, err
}

// GetTikTokPosts gets TikTok posts with pagination
func (r *SocialPostRepository) GetTikTokPosts(limit, offset int) ([]*models.SocialPost, int64, error) {
	var posts []*models.SocialPost
	var total int64

	// Count TikTok posts through join with social_accounts
	if err := r.db.Model(&models.SocialPost{}).
		Joins("JOIN social_accounts ON social_posts.social_accounts_id = social_accounts.id").
		Where("social_accounts.provider = ?", "tiktok").
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get TikTok posts with account information
	err := r.db.Preload("SocialAccount").
		Joins("JOIN social_accounts ON social_posts.social_accounts_id = social_accounts.id").
		Where("social_accounts.provider = ?", "tiktok").
		Order("social_posts.updated_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error

	return posts, total, err
}

// Update updates social post
func (r *SocialPostRepository) Update(post *models.SocialPost) error {
	return r.db.Save(post).Error
}

// DeleteOldPosts deletes old posts for a specific platform
func (r *SocialPostRepository) DeleteOldPosts(platform string, days int) error {
	return r.db.
		Joins("JOIN social_accounts ON social_posts.social_accounts_id = social_accounts.id").
		Where("social_accounts.provider = ? AND social_posts.updated_at < NOW() - INTERVAL ? DAY", platform, days).
		Delete(&models.SocialPost{}).Error
}

// GetAllSocialPosts gets all social posts from all platforms
func (r *SocialPostRepository) GetAllSocialPosts() ([]*models.SocialPost, error) {
	var posts []*models.SocialPost
	err := r.db.
		Preload("SocialAccount").
		Order("updated_at DESC").
		Find(&posts).Error

	if err != nil {
		return nil, err
	}

	return posts, nil
}

// SocialPostsSettingsRepositoryInterface defines social posts settings repository methods
type SocialPostsSettingsRepositoryInterface interface {
	Get() (*models.SocialPostsSettings, error)
	Update(settings *models.SocialPostsSettings) error
}

// SocialPostsSettingsRepository implements SocialPostsSettingsRepositoryInterface
type SocialPostsSettingsRepository struct {
	db *gorm.DB
}

// NewSocialPostsSettingsRepository creates a new social posts settings repository
func NewSocialPostsSettingsRepository(db *gorm.DB) SocialPostsSettingsRepositoryInterface {
	return &SocialPostsSettingsRepository{db: db}
}

// Get gets social posts settings
func (r *SocialPostsSettingsRepository) Get() (*models.SocialPostsSettings, error) {
	var settings models.SocialPostsSettings
	err := r.db.First(&settings).Error
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

// Update updates social posts settings
func (r *SocialPostsSettingsRepository) Update(settings *models.SocialPostsSettings) error {
	// Get existing settings first to ensure we have the correct ID
	var existingSettings models.SocialPostsSettings
	err := r.db.First(&existingSettings).Error
	if err != nil {
		// If no settings exist, create one
		if err == gorm.ErrRecordNotFound {
			return r.db.Create(settings).Error
		}
		return err
	}

	// Update only specific fields to existing record
	result := r.db.Model(&existingSettings).Updates(map[string]interface{}{
		"interval_time": settings.IntervalTime,
		"updated_at":    time.Now(),
	})

	return result.Error
}
