package router

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// setupPublicRoutes mengatur semua public routes (tidak memerlukan autentikasi)
func setupPublicRoutes(r chi.Router, deps *RouterDependencies) {
	// Root API info endpoint
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"name":          "Backend Web Imigrasi API",
			"description":   "API untuk sistem web imigrasi",
			"version":       "2.0.0",
			"api_version":   "v2",
			"status":        "active",
			"documentation": "/v2/version",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	// API version info endpoint
	r.Get("/version", func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"version":     "2.0.0",
			"api_version": "v2",
			"status":      "active",
			"description": "Backend Web Imigrasi API v2",
			"endpoints": map[string]interface{}{
				"health":                  "/v2/health",
				"auth":                    "/v2/auth/login",
				"branding":                "/v2/branding",
				"passport":                "/v2/pasport",
				"services":                "/v2/services",
				"press_releases":          "/v2/press-releases",
				"page_sections":           "/v2/page-sections",
				"social_accounts":         "/v2/accounts",
				"social_posts":            "/v2/instagram-posts, /v2/twitter-posts, /v2/facebook-posts, /v2/tiktok-posts",
				"post_detail":             "/v2/posts/{posts_id}",
				"social_posts_settings":   "/v2/admin/settings-posts (admin only)",
				"manual_updates":          "/v2/admin/manual-update-{platform}-posts (admin only)",
				"media_management":        "/v2/admin/media-info, /v2/admin/cleanup-media (admin only)",
				"short_profile":           "/v2/short-profile, /v2/admin/short-profile (admin only)",
				"vision_mission":          "/v2/vision-mission, /v2/admin/vision-mission (admin only)",
				"menus":                   "/v2/menus, /v2/admin/menus (admin only)",
				"immigration_regulations": "/v2/immigration-regulations, /v2/admin/immigration-regulations (admin only)",
				"immigration_laws":        "/v2/immigration-laws-chapter, /v2/immigration-laws, /v2/admin/immigration-laws-chapter, /v2/admin/immigration-laws (admin only)",
				"immigration_laws_pdf":    "/v2/immigration-law-pdf, /v2/admin/immigration-law-pdf (admin only)",
				"service_announcement":     "/v2/service-announcement, /v2/admin/service-announcement (admin only)",
				"immigration_complex":      "/v2/immigration-complex, /v2/admin/immigration-complex (admin only)",
				"magazines":               "/v2/magazines, /v2/magazines/{id}",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	// Health check - support both GET and HEAD methods
	r.Get("/health", deps.HealthHandler.CheckHealth)
	r.Head("/health", deps.HealthHandler.CheckHealth)

	// Public branding settings
	r.Get("/branding", deps.BrandingHandler.GetBrandingSettings)

	// Public passport API settings
	r.Get("/pasport", deps.PassportAPIHandler.GetPassportAPISettings)

	// Public service applications
	r.Get("/services", deps.ServiceHandler.GetActiveServices)

	// Public press releases
	r.Get("/press-releases", deps.PressReleaseHandler.GetPressReleases)
	r.Get("/press-releases/{id}", deps.PressReleaseHandler.GetPressReleaseByID)

	// Public page sections
	r.Get("/page-sections", deps.PageSectionHandler.GetPageSections)

	// Public social accounts
	r.Get("/accounts", deps.SocialAccountHandler.GetAccounts)

	// Public social posts
	r.Get("/instagram-posts", deps.SocialPostHandler.GetInstagramPosts)
	r.Get("/twitter-posts", deps.SocialPostHandler.GetTwitterPosts)
	r.Get("/facebook-posts", deps.SocialPostHandler.GetFacebookPosts)
	r.Get("/tiktok-posts", deps.SocialPostHandler.GetTikTokPosts)

	// Public social post detail
	r.Get("/posts/{posts_id}", deps.SocialPostHandler.GetPostDetail)

	// Public service hours
	r.Get("/service-hours", deps.ServiceHoursHandler.GetServiceHours)
	r.Get("/service-hours/{id}", deps.ServiceHoursHandler.GetServiceHourByID)

	// Public short profile
	r.Get("/short-profile", deps.ShortProfileHandler.GetShortProfile)

	// Public vision mission
	r.Get("/vision-mission", deps.VisionMissionHandler.GetVisionMission)

	// Public working area
	r.Get("/working-area", deps.WorkingAreaHandler.GetWorkingArea)

	// Public menus
	r.Get("/menus", deps.MenuHandler.GetMenus)
	// Public footer menus
	r.Get("/menus-footer", deps.MenusFooterHandler.GetMenusFooter)
	// Public footer links
	r.Get("/links-footer", deps.MenusLinksHandler.GetLinksFooter)

	// Public pages
	r.Get("/pages", deps.PagesHandler.GetPages)
	r.Get("/pages/{id}", deps.PagesHandler.GetPageByID)

	// Public integration system
	r.Get("/integration-system", deps.IntegrationSystemHandler.GetIntegrationSystem)

	// Public service announcement
	r.Get("/service-announcement", deps.ServiceAnnouncementHandler.GetServiceAnnouncement)

	// Public immigration complex
	r.Get("/immigration-complex", deps.ImmigrationComplexHandler.GetImmigrationComplex)

	// Public head office
	r.Get("/head-office", deps.HeadOfficeHandler.GetHeadOffices)

	// Public organizational structure image
	r.Get("/structure-image", deps.OrganizationalStructureImageHandler.GetStructureImage)

	// Public organizational structure list
	r.Get("/structure", deps.OrganizationalStructureHandler.GetStructures)

	// Public history
	r.Get("/history", deps.HistoryHandler.GetHistory)

	// Public immigration regulations
	r.Get("/immigration-regulations", deps.ImmigrationRegulationHandler.GetImmigrationRegulations)
	r.Get("/immigration-regulations/{id}", deps.ImmigrationRegulationHandler.GetImmigrationRegulationByID)

	// Public immigration laws
	r.Get("/immigration-laws-chapter", deps.ImmigrationLawsChapterHandler.GetImmigrationLawsChapters)
	r.Get("/immigration-laws", deps.ImmigrationLawsHandler.GetImmigrationLaws)
	r.Get("/immigration-law-pdf", deps.ImmigrationLawsPdfHandler.GetImmigrationLawsPdf)

	// Public magazines
	r.Get("/magazines", deps.MagazineHandler.GetMagazines)
	r.Get("/magazines/{id}", deps.MagazineHandler.GetMagazineByID)

	// Internal services
	r.Get("/internal-services", deps.SatuInternalServiceHandler.GetSatuInternalServices)
	r.Get("/internal-services/home", deps.SatuInternalServiceHandler.GetSatuInternalServicesForHomePage)
	r.Get("/internal-services/{id}", deps.SatuInternalServiceHandler.GetSatuInternalServiceByID)

	// Client endpoints for internship applications
	r.Route("/internship-applications", func(r chi.Router) {
		r.Get("/{id_card_number}", deps.SatuApplicationInternshipHandler.GetApplicationByID)
		r.Post("/", deps.SatuApplicationInternshipHandler.CreateApplication)
		r.Put("/{id_card_number}", deps.SatuApplicationInternshipHandler.UpdateApplication)
	})

	// Client endpoints for kain requests
	r.Route("/kain-requests", func(r chi.Router) {
		r.Get("/{id}", deps.SatuKainHandler.GetKainRequestByID)
		r.Post("/", deps.SatuKainHandler.CreateKainRequest)
	})

	// Client endpoints for button requests
	r.Route("/satu-button", func(r chi.Router) {
		r.Post("/", deps.SatuButtonHandler.CreateButtonRequest)
	})

	// Budget absorption statistics
	r.Get("/statistic/absorption", deps.BudgetAbsorptionHandler.GetAbsorptionList)
	r.Get("/statistic/absorption/chart", deps.BudgetAbsorptionHandler.GetAbsorptionChart)
	r.Get("/statistic/absorption/{id}", deps.BudgetAbsorptionHandler.GetAbsorptionByID)

	// Public services
	r.Get("/public-service", deps.PublicServiceHandler.GetPublicServices)
	r.Get("/public-service/{id}", deps.PublicServiceHandler.GetPublicServiceByID)

	// Test endpoint untuk external auth (public version)
	r.Get("/external-auth-test", func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"message": "This endpoint requires external authentication",
			"note":    "Add Authorization: Bearer <token> header to access protected endpoints",
			"version": "v2",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
}
