package cron

import (
	"encoding/json"
	"fmt"
	"log"

	"backend-go-chi/internal/config"
	"backend-go-chi/internal/models"
	"backend-go-chi/internal/services"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// CronManager mengelola semua cron job dalam aplikasi
type CronManager struct {
	cron                       *cron.Cron
	runOnStartup               bool
	db                         *gorm.DB
	apifyService               *services.ApifyService
	socialPostService          services.SocialPostServiceInterface
	socialPostsSettingsService services.SocialPostsSettingsServiceInterface
	facebookProcessor          *services.FacebookProcessor
	twitterProcessor           *services.TwitterProcessor
	instagramProcessor         *services.InstagramProcessor
	tiktokProcessor            *services.TikTokProcessor
}

// NewCronManager membuat instance baru dari CronManager
func NewCronManager(
	db *gorm.DB,
	socialPostService services.SocialPostServiceInterface,
	socialPostsSettingsService services.SocialPostsSettingsServiceInterface,
	runOnStartup bool,
	apifyConfig config.ApifyConfig,
	cfg *config.Config,
) *CronManager {
	c := cron.New(cron.WithSeconds())

	// Initialize Apify service
	if apifyConfig.APIToken == "" {
		log.Println("⚠️  APIFY_TOKEN not set, social media scraping will be disabled")
	}
	apifyService := services.NewApifyServiceWithLimits(apifyConfig)

	// Initialize MediaService
	staticDir := "./static"
	mediaService := services.NewMediaService(staticDir)

	// Initialize processors with MediaService
	facebookProcessor := services.NewFacebookProcessor(mediaService)
	twitterProcessor := services.NewTwitterProcessor(mediaService)
	instagramProcessor := services.NewInstagramProcessor(mediaService)
	tiktokProcessor := services.NewTikTokProcessor(mediaService)

	return &CronManager{
		cron:                       c,
		runOnStartup:               runOnStartup,
		db:                         db,
		apifyService:               apifyService,
		socialPostService:          socialPostService,
		socialPostsSettingsService: socialPostsSettingsService,
		facebookProcessor:          facebookProcessor,
		twitterProcessor:           twitterProcessor,
		instagramProcessor:         instagramProcessor,
		tiktokProcessor:            tiktokProcessor,
	}
}

// Start memulai semua cron job yang terdaftar
func (cm *CronManager) Start() {
	// Daftarkan semua cron job
	cm.registerSocialMediaJobs()

	// Mulai cron scheduler
	cm.cron.Start()
	log.Println("🕒 Cron jobs started")

	// Jalankan update langsung jika runOnStartup = true
	if cm.runOnStartup {
		log.Println("🚀 Running initial posts update on startup...")
		go cm.runAllSocialMediaUpdates()
	}
}

// Stop menghentikan semua cron job
func (cm *CronManager) Stop() {
	ctx := cm.cron.Stop()
	<-ctx.Done()
	log.Println("🛑 Cron jobs stopped")
}

// registerSocialMediaJobs mendaftarkan semua cron job untuk social media scraping
func (cm *CronManager) registerSocialMediaJobs() {
	// Get interval dari settings (dalam jam)
	settings, err := cm.socialPostsSettingsService.GetSocialPostsSettings()
	if err != nil {
		log.Printf("❌ Error getting social posts settings, using default 6 hours: %v", err)
		settings = &models.SocialPostsSettings{IntervalTime: 6}
	}

	// Konversi interval ke cron expression (dalam jam)
	cronExpr := fmt.Sprintf("0 0 */%d * * *", settings.IntervalTime)

	log.Printf("📅 Setting up social media cron jobs with interval: every %d hours (%s)", settings.IntervalTime, cronExpr)

	// Register Facebook cron job
	_, err = cm.cron.AddFunc(cronExpr, func() {
		log.Println("🔄 [Facebook] Starting scheduled scraping...")
		cm.updateFacebookPosts()
	})
	if err != nil {
		log.Printf("❌ Error registering Facebook cron job: %v", err)
	} else {
		log.Println("✅ Facebook cron job registered")
	}

	// Register Twitter cron job
	_, err = cm.cron.AddFunc(cronExpr, func() {
		log.Println("🔄 [Twitter] Starting scheduled scraping...")
		cm.updateTwitterPosts()
	})
	if err != nil {
		log.Printf("❌ Error registering Twitter cron job: %v", err)
	} else {
		log.Println("✅ Twitter cron job registered")
	}

	// Register Instagram cron job
	_, err = cm.cron.AddFunc(cronExpr, func() {
		log.Println("🔄 [Instagram] Starting scheduled scraping...")
		cm.updateInstagramPosts()
	})
	if err != nil {
		log.Printf("❌ Error registering Instagram cron job: %v", err)
	} else {
		log.Println("✅ Instagram cron job registered")
	}

	// Register TikTok cron job
	_, err = cm.cron.AddFunc(cronExpr, func() {
		log.Println("🔄 [TikTok] Starting scheduled scraping...")
		cm.updateTikTokPosts()
	})
	if err != nil {
		log.Printf("❌ Error registering TikTok cron job: %v", err)
	} else {
		log.Println("✅ TikTok cron job registered")
	}
}

// runAllSocialMediaUpdates menjalankan semua update social media sekaligus
func (cm *CronManager) runAllSocialMediaUpdates() {
	log.Println("🚀 Running all social media updates...")

	// Jalankan semua update secara paralel
	go cm.updateFacebookPosts()
	go cm.updateTwitterPosts()
	go cm.updateInstagramPosts()
	go cm.updateTikTokPosts()
}

// updateFacebookPosts melakukan scraping dan update Facebook posts
func (cm *CronManager) updateFacebookPosts() {
	if cm.apifyService == nil {
		log.Println("⚠️  [Facebook] Apify service not initialized, skipping Facebook update")
		return
	}

	// Get Facebook account ID
	accountID, err := cm.facebookProcessor.GetFacebookAccountID(cm.db)
	if err != nil {
		log.Printf("❌ [Facebook] Error getting account ID: %v", err)
		return
	}

	// Get Facebook page URL
	pageURL := cm.facebookProcessor.GetFacebookPageURL()

	log.Printf("📘 [Facebook] Scraping posts from: %s", pageURL)

	// Scrape posts using Apify (use 0 to trigger configured limit)
	apifyPosts, err := cm.apifyService.ScrapeFacebookPosts(pageURL, 0)
	if err != nil {
		log.Printf("❌ [Facebook] Error scraping posts: %v", err)
		return
	}

	if len(*apifyPosts) == 0 {
		log.Println("⚠️  [Facebook] No posts retrieved from Apify")
		return
	}

	// Process posts using processor
	socialPostItems, err := cm.facebookProcessor.ProcessFacebookPosts(apifyPosts)
	if err != nil {
		log.Printf("❌ [Facebook] Error processing posts: %v", err)
		return
	}

	// Save posts to database
	err = cm.saveSocialPosts(accountID, socialPostItems)
	if err != nil {
		log.Printf("❌ [Facebook] Error saving posts: %v", err)
		return
	}

	log.Printf("✅ [Facebook] Successfully updated %d posts", len(socialPostItems))
}

// updateTwitterPosts melakukan scraping dan update Twitter posts
func (cm *CronManager) updateTwitterPosts() {
	if cm.apifyService == nil {
		log.Println("⚠️  [Twitter] Apify service not initialized, skipping Twitter update")
		return
	}

	// Get Twitter account ID
	accountID, err := cm.twitterProcessor.GetTwitterAccountID(cm.db)
	if err != nil {
		log.Printf("❌ [Twitter] Error getting account ID: %v", err)
		return
	}

	log.Println("🐦 [Twitter] Scraping posts from imigrasi_soetta")

	// Scrape posts using Apify (use 0 to trigger configured limit)
	apifyPosts, err := cm.apifyService.ScrapeTwitterPosts("imigrasi_soetta", 0)
	if err != nil {
		log.Printf("❌ [Twitter] Error scraping posts: %v", err)
		return
	}

	if len(*apifyPosts) == 0 {
		log.Println("⚠️  [Twitter] No posts retrieved from Apify")
		return
	}

	// Process posts using processor
	socialPostItems, err := cm.twitterProcessor.ProcessTwitterPosts(apifyPosts)
	if err != nil {
		log.Printf("❌ [Twitter] Error processing posts: %v", err)
		return
	}

	// Save posts to database
	err = cm.saveSocialPosts(accountID, socialPostItems)
	if err != nil {
		log.Printf("❌ [Twitter] Error saving posts: %v", err)
		return
	}

	log.Printf("✅ [Twitter] Successfully updated %d posts", len(socialPostItems))
}

// updateInstagramPosts melakukan scraping dan update Instagram posts
func (cm *CronManager) updateInstagramPosts() {
	if cm.apifyService == nil {
		log.Println("⚠️  [Instagram] Apify service not initialized, skipping Instagram update")
		return
	}

	// Get Instagram account ID
	accountID, err := cm.instagramProcessor.GetInstagramAccountID(cm.db)
	if err != nil {
		log.Printf("❌ [Instagram] Error getting account ID: %v", err)
		return
	}

	// Get Instagram page URL
	pageURL := cm.instagramProcessor.GetInstagramPageURL()

	log.Printf("📷 [Instagram] Scraping posts from: %s", pageURL)

	// Scrape posts using Apify (use 0 to trigger configured limit)
	apifyPosts, err := cm.apifyService.ScrapeInstagramPosts(pageURL, 0)
	if err != nil {
		log.Printf("❌ [Instagram] Error scraping posts: %v", err)
		return
	}

	if len(*apifyPosts) == 0 {
		log.Println("⚠️  [Instagram] No posts retrieved from Apify")
		return
	}

	// Process posts using processor
	socialPostItems, err := cm.instagramProcessor.ProcessInstagramPosts(apifyPosts)
	if err != nil {
		log.Printf("❌ [Instagram] Error processing posts: %v", err)
		return
	}

	// Save posts to database
	err = cm.saveSocialPosts(accountID, socialPostItems)
	if err != nil {
		log.Printf("❌ [Instagram] Error saving posts: %v", err)
		return
	}

	log.Printf("✅ [Instagram] Successfully updated %d posts", len(socialPostItems))
}

// updateTikTokPosts melakukan scraping dan update TikTok posts
func (cm *CronManager) updateTikTokPosts() {
	if cm.apifyService == nil {
		log.Println("⚠️  [TikTok] Apify service not initialized, skipping TikTok update")
		return
	}

	// Get TikTok account ID
	accountID, err := cm.tiktokProcessor.GetTikTokAccountID(cm.db)
	if err != nil {
		log.Printf("❌ [TikTok] Error getting account ID: %v", err)
		return
	}

	log.Println("🎵 [TikTok] Scraping posts from imigrasi.soekarnohatta")

	// Scrape posts using Apify (use 0 to trigger configured limit)
	apifyPosts, err := cm.apifyService.ScrapeTikTokPosts("imigrasi.soekarnohatta", 0)
	if err != nil {
		log.Printf("❌ [TikTok] Error scraping posts: %v", err)
		return
	}

	if len(*apifyPosts) == 0 {
		log.Println("⚠️  [TikTok] No posts retrieved from Apify")
		return
	}

	// Process posts using processor
	socialPostItems, err := cm.tiktokProcessor.ProcessTikTokPosts(apifyPosts)
	if err != nil {
		log.Printf("❌ [TikTok] Error processing posts: %v", err)
		return
	}

	// Save posts to database
	err = cm.saveSocialPosts(accountID, socialPostItems)
	if err != nil {
		log.Printf("❌ [TikTok] Error saving posts: %v", err)
		return
	}

	log.Printf("✅ [TikTok] Successfully updated %d posts", len(socialPostItems))
}

// saveSocialPosts menyimpan posts ke database
func (cm *CronManager) saveSocialPosts(accountID uint, socialPostItems []*models.SocialPostItem) error {
	// Convert social post items to JSON
	postsContent, err := json.Marshal(socialPostItems)
	if err != nil {
		return fmt.Errorf("failed to marshal posts content: %w", err)
	}

	// Check if social post record exists for this account
	var existingPost models.SocialPost
	err = cm.db.Where("social_accounts_id = ?", accountID).First(&existingPost).Error

	if err == gorm.ErrRecordNotFound {
		// Create new record
		newPost := models.SocialPost{
			SocialAccountsID: accountID,
			PostsContent:     string(postsContent),
		}

		return cm.db.Create(&newPost).Error
	} else if err != nil {
		return fmt.Errorf("failed to check existing post: %w", err)
	}

	// Update existing record
	existingPost.PostsContent = string(postsContent)
	return cm.db.Save(&existingPost).Error
}

// Public methods untuk manual trigger (bisa dipanggil dari handlers)
func (cm *CronManager) ManualUpdateFacebookPosts() {
	go cm.updateFacebookPosts()
}

func (cm *CronManager) ManualUpdateTwitterPosts() {
	go cm.updateTwitterPosts()
}

func (cm *CronManager) ManualUpdateInstagramPosts() {
	go cm.updateInstagramPosts()
}

func (cm *CronManager) ManualUpdateTikTokPosts() {
	go cm.updateTikTokPosts()
}

func (cm *CronManager) ManualUpdateAllSocialMedia() {
	go cm.runAllSocialMediaUpdates()
}

// UpdateInterval mengupdate interval cron jobs berdasarkan settings terbaru dari database
func (cm *CronManager) UpdateInterval() error {
	log.Println("🔄 Updating cron interval from database...")

	// Stop existing cron jobs
	cm.cron.Stop()

	// Create new cron instance
	cm.cron = cron.New(cron.WithSeconds())

	// Re-register social media jobs with new interval
	cm.registerSocialMediaJobs()

	// Start cron again
	cm.cron.Start()

	log.Println("✅ Cron interval updated successfully")
	return nil
}

// registerHelloWorldJob mendaftarkan cron job sederhana yang mencetak "Hello World" (untuk testing)
func (cm *CronManager) registerHelloWorldJob() {
	// Jalankan setiap 10 detik
	_, err := cm.cron.AddFunc("*/10 * * * * *", func() {
		log.Printf("⏰ [%s] Hello World", "2024-01-01T00:00:00Z")
	})

	if err != nil {
		log.Printf("❌ Error registering hello world cron job: %v", err)
	} else {
		log.Println("✅ Hello world cron job registered")
	}
}
