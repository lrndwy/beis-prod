package seeds

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"backend-go-chi/internal/models"

	"gorm.io/gorm"
)

// SocialPostsSeeder handles seeding social posts data
type SocialPostsSeeder struct {
	db              *gorm.DB
	PostsPerAccount int // Number of posts to create per social account
}

// NewSocialPostsSeeder creates a new social posts seeder
func NewSocialPostsSeeder(db *gorm.DB) *SocialPostsSeeder {
	return &SocialPostsSeeder{
		db:              db,
		PostsPerAccount: 3, // Default: 3 posts per account
	}
}

// NewSocialPostsSeederWithConfig creates a new social posts seeder with custom configuration
func NewSocialPostsSeederWithConfig(db *gorm.DB, postsPerAccount int) *SocialPostsSeeder {
	return &SocialPostsSeeder{
		db:              db,
		PostsPerAccount: postsPerAccount,
	}
}

// GetName returns the seeder name
func (s *SocialPostsSeeder) GetName() string {
	return "Social Posts Seeder"
}

// GetDescription returns the seeder description
func (s *SocialPostsSeeder) GetDescription() string {
	return "Seeds social media posts data with empty content"
}

// CanRun checks if the seeder can run
func (s *SocialPostsSeeder) CanRun() bool {
	var count int64
	s.db.Model(&models.SocialPost{}).Count(&count)
	return count == 0
}

// Seed runs the seeder
func (s *SocialPostsSeeder) Seed() error {
	log.Println("🌱 Seeding social posts...")

	// Get all social accounts to create posts for each
	var socialAccounts []models.SocialAccount
	if err := s.db.Find(&socialAccounts).Error; err != nil {
		return fmt.Errorf("failed to fetch social accounts: %v", err)
	}

	if len(socialAccounts) == 0 {
		log.Println("⚠️  No social accounts found, skipping social posts seeding")
		return nil
	}

	// Create sample posts for each social account
	for _, account := range socialAccounts {
		// Generate sample posts
		var samplePosts []models.SocialPostItem
		for i := 1; i <= s.PostsPerAccount; i++ {
			postItem := models.SocialPostItem{
				PostID:        fmt.Sprintf("seed_post_%d_%d", account.ID, i),
				PostURL:       fmt.Sprintf("https://%s.com/post/seed_%d_%d", account.Provider, account.ID, i),
				Caption:       fmt.Sprintf("Sample post %d for %s account", i, account.Provider),
				Images:        []string{fmt.Sprintf("https://example.com/image_%d.jpg", i)},
				VideoURL:      "",
				LikesCount:    i * 10,
				SharesCount:   i * 5,
				CommentsCount: i * 3,
				ViewsCount:    i * 50,
				PublishedAt:   time.Now().Add(-time.Duration(i) * time.Hour),
			}
			samplePosts = append(samplePosts, postItem)
		}

		// Convert to JSON
		postsJSON, err := json.Marshal(samplePosts)
		if err != nil {
			return fmt.Errorf("failed to marshal sample posts for %s: %v", account.Provider, err)
		}

		// Create single record per account
		socialPost := models.SocialPost{
			SocialAccountsID: account.ID,
			PostsContent:     string(postsJSON),
			UpdatedAt:        time.Now(),
		}

		if err := s.db.Create(&socialPost).Error; err != nil {
			return fmt.Errorf("failed to create social posts for account %s: %v", account.Provider, err)
		}

		log.Printf("✅ Created %d sample posts for %s account", s.PostsPerAccount, account.Provider)
	}

	log.Printf("✅ Social posts seeded successfully! Created %d posts per account for %d accounts", s.PostsPerAccount, len(socialAccounts))
	return nil
}
