package router

import (
	"encoding/json"
	"net/http"

	authMiddleware "backend-go-chi/internal/middleware/auth"

	"github.com/go-chi/chi/v5"
)

// setupAdminRoutes mengatur semua admin routes (memerlukan role ADMIN)
func setupAdminRoutes(r chi.Router, deps *RouterDependencies) {
	// Admin routes (memerlukan role ADMIN)
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware.AuthMiddleware(deps.ExternalAuthService))
		r.Use(authMiddleware.RequireRole("ADMIN"))

		// Admin branding settings
		r.Post("/admin/branding", deps.BrandingHandler.UpdateBrandingSettings)

		// Admin passport API settings
		r.Put("/admin/pasport", deps.PassportAPIHandler.UpdatePassportAPISettings)

		// Admin service applications
		r.Route("/admin/services", func(r chi.Router) {
			r.Post("/", deps.ServiceHandler.CreateService)
			r.Get("/", deps.ServiceHandler.GetAllServices)
			r.Get("/{id}", deps.ServiceHandler.GetServiceByID)
			r.Put("/{id}", deps.ServiceHandler.UpdateService)
			r.Delete("/{id}", deps.ServiceHandler.DeleteService)
		})

		// Admin press releases
		r.Route("/admin/press-releases", func(r chi.Router) {
			r.Post("/", deps.PressReleaseHandler.CreatePressRelease)
			r.Get("/", deps.PressReleaseHandler.GetAllPressReleases)
			r.Get("/{id}", deps.PressReleaseHandler.GetAdminPressReleaseByID)
			r.Put("/{id}", deps.PressReleaseHandler.UpdatePressRelease)
			r.Delete("/{id}", deps.PressReleaseHandler.DeletePressRelease)
		})

		// Admin page sections
		r.Route("/admin/page-sections", func(r chi.Router) {
			r.Get("/", deps.PageSectionHandler.GetAllPageSections)
			r.Put("/{id}", deps.PageSectionHandler.UpdatePageSection)
		})

		// Admin social accounts
		r.Route("/admin/social-accounts", func(r chi.Router) {
			r.Get("/", deps.SocialAccountHandler.GetSocialAccounts)
			r.Put("/{id}", deps.SocialAccountHandler.UpdateSocialAccount)
		})

		// Admin social posts manual update menggunakan cronjob system
		r.Get("/admin/manual-update-facebook-posts", func(w http.ResponseWriter, r *http.Request) {
			deps.CronManager.ManualUpdateFacebookPosts()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Facebook scraping job triggered successfully",
				"status":  "triggered",
			})
		})

		r.Get("/admin/manual-update-twitter-posts", func(w http.ResponseWriter, r *http.Request) {
			deps.CronManager.ManualUpdateTwitterPosts()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Twitter scraping job triggered successfully",
				"status":  "triggered",
			})
		})

		r.Get("/admin/manual-update-instagram-posts", func(w http.ResponseWriter, r *http.Request) {
			deps.CronManager.ManualUpdateInstagramPosts()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Instagram scraping job triggered successfully",
				"status":  "triggered",
			})
		})

		r.Get("/admin/manual-update-tiktok-posts", func(w http.ResponseWriter, r *http.Request) {
			deps.CronManager.ManualUpdateTikTokPosts()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message": "TikTok scraping job triggered successfully",
				"status":  "triggered",
			})
		})

		r.Get("/admin/manual-update-all-posts", func(w http.ResponseWriter, r *http.Request) {
			deps.CronManager.ManualUpdateAllSocialMedia()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message": "All social media scraping jobs triggered successfully",
				"status":  "triggered",
			})
		})

		// Admin social posts settings
		r.Get("/admin/settings-posts", deps.SocialPostsSettingsHandler.GetSocialPostsSettings)
		r.Put("/admin/update-settings-posts", deps.SocialPostsSettingsHandler.UpdateSocialPostsSettings)

		// Admin media management
		r.Get("/admin/media-info", deps.MediaHandler.GetMediaInfo)
		r.Delete("/admin/cleanup-media", deps.MediaHandler.CleanupOldMedia)

		// Admin service hours
		r.Get("/admin/service-hours", deps.ServiceHoursHandler.GetAdminServiceHours)
		r.Get("/admin/service-hours/{id}", deps.ServiceHoursHandler.GetAdminServiceHourByID)
		r.Put("/admin/service-hours/{id}", deps.ServiceHoursHandler.UpdateAdminServiceHour)

		// Admin budget absorption
		r.Route("/admin/statistic/absorption", func(r chi.Router) {
			r.Get("/", deps.BudgetAbsorptionHandler.GetAdminAbsorptionList)
			r.Get("/{id}", deps.BudgetAbsorptionHandler.GetAdminAbsorptionByID)
			r.Post("/", deps.BudgetAbsorptionHandler.CreateAbsorption)
			r.Put("/{id}", deps.BudgetAbsorptionHandler.UpdateAbsorption)
			r.Delete("/{id}", deps.BudgetAbsorptionHandler.DeleteAbsorption)
		})

		// Admin short profile
		r.Get("/admin/short-profile", deps.ShortProfileHandler.GetAdminShortProfile)
		r.Put("/admin/short-profile", deps.ShortProfileHandler.UpdateAdminShortProfile)

		// Admin vision mission
		r.Get("/admin/vision-mission", deps.VisionMissionHandler.GetAdminVisionMission)
		r.Put("/admin/vision-mission", deps.VisionMissionHandler.UpdateAdminVisionMission)

		// Admin working area
		r.Get("/admin/working-area", deps.WorkingAreaHandler.GetAdminWorkingArea)
		r.Post("/admin/working-area", deps.WorkingAreaHandler.UpdateAdminWorkingArea)

		// Admin menus
		r.Route("/admin/menus", func(r chi.Router) {
			r.Get("/", deps.MenuHandler.GetAdminMenus)
			r.Post("/", deps.MenuHandler.CreateMenu)
			r.Put("/{id}", deps.MenuHandler.UpdateMenu)
			r.Delete("/{id}", deps.MenuHandler.DeleteMenu)
			r.Patch("/reorder", deps.MenuHandler.ReorderMenus)
		})

		// Admin footer menus
		r.Route("/admin/menus-footer", func(r chi.Router) {
			r.Get("/", deps.MenusFooterHandler.GetAdminMenusFooter)
			r.Post("/", deps.MenusFooterHandler.CreateMenuFooter)
			r.Put("/{id}", deps.MenusFooterHandler.UpdateMenuFooter)
			r.Delete("/{id}", deps.MenusFooterHandler.DeleteMenuFooter)
			r.Patch("/reorder", deps.MenusFooterHandler.ReorderMenusFooter)
		})

		// Admin footer links
		r.Route("/admin/links-footer", func(r chi.Router) {
			r.Get("/", deps.MenusLinksHandler.GetAdminLinksFooter)
			r.Post("/", deps.MenusLinksHandler.CreateLinkFooter)
			r.Put("/{id}", deps.MenusLinksHandler.UpdateLinkFooter)
			r.Delete("/{id}", deps.MenusLinksHandler.DeleteLinkFooter)
			r.Patch("/reorder", deps.MenusLinksHandler.ReorderLinksFooter)
		})

		// Admin pages
		r.Route("/admin/pages", func(r chi.Router) {
			r.Get("/", deps.PagesHandler.GetAdminPages)
			r.Get("/{id}", deps.PagesHandler.GetAdminPageByID)
			r.Put("/{id}", deps.PagesHandler.UpdatePage)
		})

		// Admin integration system
		r.Get("/admin/integration-system", deps.IntegrationSystemHandler.GetAdminIntegrationSystem)
		r.Put("/admin/integration-system", deps.IntegrationSystemHandler.UpdateAdminIntegrationSystem)

		// Admin service announcement
		r.Get("/admin/service-announcement", deps.ServiceAnnouncementHandler.GetAdminServiceAnnouncement)
		r.Put("/admin/service-announcement", deps.ServiceAnnouncementHandler.UpdateAdminServiceAnnouncement)

		// Admin immigration complex
		r.Get("/admin/immigration-complex", deps.ImmigrationComplexHandler.GetAdminImmigrationComplex)
		r.Put("/admin/immigration-complex", deps.ImmigrationComplexHandler.UpdateAdminImmigrationComplex)

		// Admin head office
		r.Get("/admin/head-office", deps.HeadOfficeHandler.GetAdminHeadOffices)
		r.Post("/admin/head-office", deps.HeadOfficeHandler.CreateHeadOffice)
		r.Put("/admin/head-office/{id}", deps.HeadOfficeHandler.UpdateHeadOffice)
		r.Delete("/admin/head-office/{id}", deps.HeadOfficeHandler.DeleteHeadOffice)

		// Admin organizational structure image
		r.Get("/admin/structure-image", deps.OrganizationalStructureImageHandler.GetAdminStructureImage)
		r.Post("/admin/structure-image", deps.OrganizationalStructureImageHandler.UpdateStructureImage)

		// Admin organizational structure list + update
		r.Get("/admin/structure", deps.OrganizationalStructureHandler.GetAdminStructures)
		r.Post("/admin/structure/{id}", deps.OrganizationalStructureHandler.UpdateStructure)

		// Admin history
		r.Route("/admin/history", func(r chi.Router) {
			r.Get("/", deps.HistoryHandler.GetAdminHistory)
			r.Post("/", deps.HistoryHandler.CreateHistory)
			r.Put("/{id}", deps.HistoryHandler.UpdateHistory)
			r.Delete("/{id}", deps.HistoryHandler.DeleteHistory)
		})

		// Admin immigration regulations
		r.Route("/admin/immigration-regulations", func(r chi.Router) {
			r.Get("/", deps.ImmigrationRegulationHandler.GetAdminImmigrationRegulations)
			r.Get("/{id}", deps.ImmigrationRegulationHandler.GetAdminImmigrationRegulationByID)
			r.Post("/", deps.ImmigrationRegulationHandler.CreateImmigrationRegulation)
			r.Post("/{id}", deps.ImmigrationRegulationHandler.UpdateImmigrationRegulation)
			r.Delete("/{id}", deps.ImmigrationRegulationHandler.DeleteImmigrationRegulation)
		})

		// Admin immigration laws chapters
		r.Route("/admin/immigration-laws-chapter", func(r chi.Router) {
			r.Get("/", deps.ImmigrationLawsChapterHandler.GetAdminImmigrationLawsChapters)
			r.Post("/", deps.ImmigrationLawsChapterHandler.CreateImmigrationLawsChapter)
			r.Put("/{id}", deps.ImmigrationLawsChapterHandler.UpdateImmigrationLawsChapter)
			r.Delete("/{id}", deps.ImmigrationLawsChapterHandler.DeleteImmigrationLawsChapter)
		})

		// Admin immigration laws
		r.Route("/admin/immigration-laws", func(r chi.Router) {
			r.Get("/", deps.ImmigrationLawsHandler.GetAdminImmigrationLaws)
			r.Post("/", deps.ImmigrationLawsHandler.CreateImmigrationLaws)
			r.Put("/{id}", deps.ImmigrationLawsHandler.UpdateImmigrationLaws)
			r.Delete("/{id}", deps.ImmigrationLawsHandler.DeleteImmigrationLaws)
		})

		// Admin immigration laws PDF
		r.Route("/admin/immigration-law-pdf", func(r chi.Router) {
			r.Get("/", deps.ImmigrationLawsPdfHandler.GetAdminImmigrationLawsPdf)
			r.Put("/", deps.ImmigrationLawsPdfHandler.UpdateImmigrationLawsPdf)
		})

		r.Route("/admin/internal-services", func(r chi.Router) {
			r.Get("/", deps.SatuInternalServiceHandler.GetAdminSatuInternalServices)
			r.Get("/{id}", deps.SatuInternalServiceHandler.GetAdminSatuInternalServiceByID)
			r.Post("/", deps.SatuInternalServiceHandler.CreateSatuInternalService)
			r.Put("/{id}", deps.SatuInternalServiceHandler.UpdateSatuInternalService)
			r.Delete("/{id}", deps.SatuInternalServiceHandler.DeleteSatuInternalService)
		})

		// Admin endpoints for internship applications
		r.Route("/admin/internship-applications", func(r chi.Router) {
			r.Get("/", deps.SatuApplicationInternshipHandler.GetAllApplications)
			r.Get("/{id}", deps.SatuApplicationInternshipHandler.GetApplicationByIDAdmin)
			r.Put("/{id}", deps.SatuApplicationInternshipHandler.UpdateApplicationAdmin)
			r.Delete("/{id}", deps.SatuApplicationInternshipHandler.DeleteApplication)
		})

		// Admin endpoints for kain requests
		r.Route("/admin/kain-requests", func(r chi.Router) {
			r.Get("/", deps.SatuKainHandler.GetAllKainRequests)
			r.Get("/{id}", deps.SatuKainHandler.GetKainRequestByIDAdmin)
			r.Put("/{id}", deps.SatuKainHandler.UpdateKainRequestAdmin)
			r.Delete("/{id}", deps.SatuKainHandler.DeleteKainRequest)
		})

		// Admin endpoints for button requests
		r.Route("/admin/satu-button", func(r chi.Router) {
			r.Get("/", deps.SatuButtonHandler.GetAllButtonRequests)
			r.Get("/{id}", deps.SatuButtonHandler.GetButtonRequestByID)
			r.Delete("/{id}", deps.SatuButtonHandler.DeleteButtonRequest)
		})

		// Admin endpoints for public services
		r.Route("/admin/public-service", func(r chi.Router) {
			r.Get("/", deps.PublicServiceHandler.GetAdminPublicServices)
			r.Post("/", deps.PublicServiceHandler.CreateAdminPublicService)
			r.Put("/{id}", deps.PublicServiceHandler.UpdateAdminPublicService)
			r.Delete("/{id}", deps.PublicServiceHandler.DeleteAdminPublicService)
		})

		// Admin endpoints for public service sections
		r.Route("/admin/public-service-section", func(r chi.Router) {
			r.Get("/", deps.PublicServiceHandler.GetAdminPublicServiceSections)
			r.Post("/", deps.PublicServiceHandler.CreateAdminPublicServiceSection)
			r.Put("/{id}", deps.PublicServiceHandler.UpdateAdminPublicServiceSection)
			r.Delete("/{id}", deps.PublicServiceHandler.DeleteAdminPublicServiceSection)
		})

		// Admin endpoints for data export
		r.Route("/admin/export", func(r chi.Router) {
			r.Get("/internship-applications", deps.ExportHandler.ExportInternshipApplications)
			r.Get("/kain-requests", deps.ExportHandler.ExportKainRequests)
			r.Get("/button-requests", deps.ExportHandler.ExportButtonRequests)
			r.Get("/all-data", deps.ExportHandler.ExportAllData)
		})
	})
}
