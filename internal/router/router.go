package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"

	"backend-go-chi/internal/auth"
	"backend-go-chi/internal/config"
	"backend-go-chi/internal/cron"
	"backend-go-chi/internal/handlers"
	"backend-go-chi/internal/middleware/security"
)

// RouterDependencies berisi semua dependencies yang dibutuhkan oleh router
type RouterDependencies struct {
	Cfg                                 *config.Config
	ExternalAuthService                 *auth.ExternalAuthService
	CronManager                         *cron.CronManager
	HealthHandler                       *handlers.HealthHandler
	BrandingHandler                     *handlers.BrandingSettingsHandler
	PassportAPIHandler                  *handlers.PassportAPISettingsHandler
	ServiceHandler                      *handlers.ServiceApplicationHandler
	PressReleaseHandler                 *handlers.PressReleaseHandler
	PageSectionHandler                  *handlers.PageSectionHandler
	SocialAccountHandler                *handlers.SocialAccountHandler
	SocialPostHandler                   *handlers.SocialPostHandler
	SocialPostsSettingsHandler          *handlers.SocialPostsSettingsHandler
	UserHandler                         *handlers.UserHandler
	MediaHandler                        *handlers.MediaHandler
	ServiceHoursHandler                 *handlers.ServiceHoursHandler
	ShortProfileHandler                 *handlers.ShortProfileHandler
	VisionMissionHandler                *handlers.VisionMissionHandler
	WorkingAreaHandler                  *handlers.WorkingAreaHandler
	MenuHandler                         *handlers.MenuHandler
	MenusFooterHandler                  *handlers.MenusFooterHandler
	MenusLinksHandler                   *handlers.MenusLinksHandler
	PagesHandler                        *handlers.PagesHandler
	HistoryHandler                      *handlers.HistoryHandler
	IntegrationSystemHandler            *handlers.IntegrationSystemHandler
	HeadOfficeHandler                   *handlers.HeadOfficeHandler
	OrganizationalStructureImageHandler *handlers.OrganizationalStructureImageHandler
	OrganizationalStructureHandler      *handlers.OrganizationalStructureHandler
	ImmigrationRegulationHandler        *handlers.ImmigrationRegulationHandler
	ImmigrationLawsChapterHandler       *handlers.ImmigrationLawsChapterHandler
	ImmigrationLawsHandler              *handlers.ImmigrationLawsHandler
	ImmigrationLawsPdfHandler           *handlers.ImmigrationLawsPdfHandler
	MagazineHandler                     *handlers.MagazineHandler
	SatuInternalServiceHandler          *handlers.SatuInternalServiceHandler
	SatuApplicationInternshipHandler    *handlers.SatuApplicationInternshipHandler
	SatuKainHandler                     *handlers.SatuKainHandler
	SatuButtonHandler                   *handlers.SatuButtonHandler
	BudgetAbsorptionHandler             *handlers.BudgetAbsorptionHandler
	ServiceAnnouncementHandler          *handlers.ServiceAnnouncementHandler
	ImmigrationComplexHandler           *handlers.ImmigrationComplexHandler
	ExportHandler                       *handlers.ExportHandler
	PublicServiceHandler                *handlers.PublicServiceHandler
}

// NewRouterDependencies membuat instance baru dari RouterDependencies
func NewRouterDependencies(
	cfg *config.Config,
	externalAuthService *auth.ExternalAuthService,
	cronManager *cron.CronManager,
	healthHandler *handlers.HealthHandler,
	brandingHandler *handlers.BrandingSettingsHandler,
	passportAPIHandler *handlers.PassportAPISettingsHandler,
	serviceHandler *handlers.ServiceApplicationHandler,
	pressReleaseHandler *handlers.PressReleaseHandler,
	pageSectionHandler *handlers.PageSectionHandler,
	socialAccountHandler *handlers.SocialAccountHandler,
	socialPostHandler *handlers.SocialPostHandler,
	socialPostsSettingsHandler *handlers.SocialPostsSettingsHandler,
	userHandler *handlers.UserHandler,
	mediaHandler *handlers.MediaHandler,
	serviceHoursHandler *handlers.ServiceHoursHandler,
	shortProfileHandler *handlers.ShortProfileHandler,
	visionMissionHandler *handlers.VisionMissionHandler,
	workingAreaHandler *handlers.WorkingAreaHandler,
	menuHandler *handlers.MenuHandler,
	menusFooterHandler *handlers.MenusFooterHandler,
	menusLinksHandler *handlers.MenusLinksHandler,
	pagesHandler *handlers.PagesHandler,
	historyHandler *handlers.HistoryHandler,
	integrationSystemHandler *handlers.IntegrationSystemHandler,
	headOfficeHandler *handlers.HeadOfficeHandler,
	organizationalStructureImageHandler *handlers.OrganizationalStructureImageHandler,
	organizationalStructureHandler *handlers.OrganizationalStructureHandler,
	immigrationRegulationHandler *handlers.ImmigrationRegulationHandler,
	immigrationLawsChapterHandler *handlers.ImmigrationLawsChapterHandler,
	immigrationLawsHandler *handlers.ImmigrationLawsHandler,
	immigrationLawsPdfHandler *handlers.ImmigrationLawsPdfHandler,
	magazineHandler *handlers.MagazineHandler,
	satuInternalServiceHandler *handlers.SatuInternalServiceHandler,
	satuApplicationInternshipHandler *handlers.SatuApplicationInternshipHandler,
	satuKainHandler *handlers.SatuKainHandler,
	satuButtonHandler *handlers.SatuButtonHandler,
	budgetAbsorptionHandler *handlers.BudgetAbsorptionHandler,
	serviceAnnouncementHandler *handlers.ServiceAnnouncementHandler,
	immigrationComplexHandler *handlers.ImmigrationComplexHandler,
	exportHandler *handlers.ExportHandler,
	publicServiceHandler *handlers.PublicServiceHandler,
) *RouterDependencies {
	return &RouterDependencies{
		Cfg:                                 cfg,
		ExternalAuthService:                 externalAuthService,
		CronManager:                         cronManager,
		HealthHandler:                       healthHandler,
		BrandingHandler:                     brandingHandler,
		PassportAPIHandler:                  passportAPIHandler,
		ServiceHandler:                      serviceHandler,
		PressReleaseHandler:                 pressReleaseHandler,
		PageSectionHandler:                  pageSectionHandler,
		SocialAccountHandler:                socialAccountHandler,
		SocialPostHandler:                   socialPostHandler,
		SocialPostsSettingsHandler:          socialPostsSettingsHandler,
		UserHandler:                         userHandler,
		MediaHandler:                        mediaHandler,
		ServiceHoursHandler:                 serviceHoursHandler,
		ShortProfileHandler:                 shortProfileHandler,
		VisionMissionHandler:                visionMissionHandler,
		WorkingAreaHandler:                  workingAreaHandler,
		MenuHandler:                         menuHandler,
		MenusFooterHandler:                  menusFooterHandler,
		MenusLinksHandler:                   menusLinksHandler,
		PagesHandler:                        pagesHandler,
		HistoryHandler:                      historyHandler,
		IntegrationSystemHandler:            integrationSystemHandler,
		HeadOfficeHandler:                   headOfficeHandler,
		OrganizationalStructureImageHandler: organizationalStructureImageHandler,
		OrganizationalStructureHandler:      organizationalStructureHandler,
		ImmigrationRegulationHandler:        immigrationRegulationHandler,
		ImmigrationLawsChapterHandler:       immigrationLawsChapterHandler,
		ImmigrationLawsHandler:              immigrationLawsHandler,
		ImmigrationLawsPdfHandler:           immigrationLawsPdfHandler,
		MagazineHandler:                     magazineHandler,
		SatuInternalServiceHandler:          satuInternalServiceHandler,
		SatuApplicationInternshipHandler:    satuApplicationInternshipHandler,
		SatuKainHandler:                     satuKainHandler,
		SatuButtonHandler:                   satuButtonHandler,
		BudgetAbsorptionHandler:             budgetAbsorptionHandler,
		ServiceAnnouncementHandler:          serviceAnnouncementHandler,
		ImmigrationComplexHandler:           immigrationComplexHandler,
		ExportHandler:                       exportHandler,
		PublicServiceHandler:                publicServiceHandler,
	}
}

// SetupRouter membuat dan mengkonfigurasi router utama
func SetupRouter(deps *RouterDependencies) chi.Router {
	r := chi.NewRouter()

	// Basic middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Security middleware
	r.Use(security.SecurityHeaders)
	r.Use(security.ContentTypeValidation)

	// Rate limiting
	r.Use(httprate.LimitByIP(100, 1*time.Minute))

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   deps.Cfg.CORS.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// API v2 routes
	r.Route("/v2", func(r chi.Router) {
		// Setup routes dari berbagai file
		setupPublicRoutes(r, deps)
		setupAuthRoutes(r, deps)
		setupAdminRoutes(r, deps)
	})

	// Serve static files
	fileServer := http.FileServer(http.Dir("./static/"))
	r.Handle("/static/*", http.StripPrefix("/static", fileServer))

	return r
}
