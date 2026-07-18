package routes

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "github.com/workshopin/backend/docs/swagger"
	"github.com/workshopin/backend/internal/config"
	"github.com/workshopin/backend/internal/constants"
	"github.com/workshopin/backend/internal/handlers"
	"github.com/workshopin/backend/internal/middleware"
	"github.com/workshopin/backend/internal/payments"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/internal/services"
	"gorm.io/gorm"
)

// SetupRouter creates and configures the Gin engine with all route groups,
// middleware, and handler wiring. It follows the layered architecture:
//
//	Repository -> Service -> Handler -> Route
func SetupRouter(
	cfg *config.Config,
	db *gorm.DB,
) *gin.Engine {
	r := gin.New()

	// ── Global middleware ────────────────────────────────────────────────
	r.Use(gin.Recovery())
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORS(&cfg.CORS))

	// ── Health check ─────────────────────────────────────────────────────
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// ── Swagger UI ──────────────────────────────────────────────────────
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ── Static files (uploaded banners, etc.) ────────────────────────────
	os.MkdirAll("public/banners", 0o755)
	r.Static("/public", "./public")

	// ── Wire repositories ────────────────────────────────────────────────
	userRepo := repositories.NewUserRepository(db)
	roleRepo := repositories.NewRoleRepository(db)
	orgRepo := repositories.NewOrganizerRepository(db)
	bankAccountOrgRepo := repositories.NewBankAccountOrganizerRepository(db)
	eventRepo := repositories.NewEventRepository(db)
	ticketRepo := repositories.NewTicketRepository(db)
	participantRepo := repositories.NewParticipantRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)
	settlementRepo := repositories.NewSettlementRepository(db)
	refundRepo := repositories.NewRefundRepository(db)
	supportTicketRepo := repositories.NewSupportTicketRepository(db)
	checkinRepo := repositories.NewEventCheckinRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)
	facilityRepo := repositories.NewFacilityRepository(db)
	bankRepo := repositories.NewBankRepository(db)

	// ── Wire services ────────────────────────────────────────────────────
	authService := services.NewAuthService(userRepo, roleRepo)
	userService := services.NewUserService(userRepo)
	organizerService := services.NewOrganizerService(orgRepo, bankAccountOrgRepo, bankRepo)
	eventService := services.NewEventService(eventRepo, orgRepo, categoryRepo, facilityRepo, ticketRepo)
	ticketService := services.NewTicketService(ticketRepo, eventRepo, orgRepo)
	participantService := services.NewParticipantService(participantRepo, eventRepo, ticketRepo)

	// ── Wire payment provider ────────────────────────────────────────────
	var paymentProvider payments.PaymentProvider
	switch cfg.Payment.DefaultGateway {
	case "midtrans":
		paymentProvider = payments.NewMidtransProvider(cfg.Payment.MidtransServerKey, cfg.Payment.MidtransWebhookSecret)
	default:
		paymentProvider = payments.NewXenditProvider(cfg.Payment.XenditAPIKey, cfg.Payment.XenditWebhookSecret)
	}

	transactionService := services.NewTransactionService(transactionRepo, participantRepo, ticketRepo, paymentProvider)
	settlementService := services.NewSettlementService(settlementRepo)
	refundService := services.NewRefundService(refundRepo, transactionRepo)
	supportTicketService := services.NewSupportTicketService(supportTicketRepo)
	checkinService := services.NewEventCheckinService(checkinRepo, participantRepo, eventRepo)
	categoryService := services.NewCategoryService(categoryRepo)
	facilityService := services.NewFacilityService(facilityRepo)
	bankService := services.NewBankService(bankRepo)

	// ── Wire handlers ────────────────────────────────────────────────────
	authHandler := handlers.NewAuthHandler(authService, &cfg.JWT)
	userHandler := handlers.NewUserHandler(userService)
	organizerHandler := handlers.NewOrganizerHandler(organizerService)
	eventHandler := handlers.NewEventHandler(eventService, organizerService)
	ticketHandler := handlers.NewTicketHandler(ticketService)
	participantHandler := handlers.NewParticipantHandler(participantService)
	transactionHandler := handlers.NewTransactionHandler(transactionService, &cfg.Payment)
	settlementHandler := handlers.NewSettlementHandler(settlementService)
	refundHandler := handlers.NewRefundHandler(refundService)
	supportTicketHandler := handlers.NewSupportTicketHandler(supportTicketService)
	checkinHandler := handlers.NewCheckinHandler(checkinService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	facilityHandler := handlers.NewFacilityHandler(facilityService)
	bankHandler := handlers.NewBankHandler(bankService)

	// ── Auth middleware instance ─────────────────────────────────────────
	authMW := middleware.NewAuthMiddleware(&cfg.JWT)

	// ── Route groups ─────────────────────────────────────────────────────
	v1 := r.Group("/api/v1")

	// Public routes (no authentication required)
	public := v1.Group("")
	{
		public.POST("/auth/register", authHandler.Register)
		public.POST("/auth/login", authHandler.Login)
		public.POST("/auth/refresh", authHandler.RefreshToken)

		public.GET("/events", eventHandler.List)
		public.GET("/events/:uuid", eventHandler.GetByUUID)
		public.GET("/events/:uuid/tickets", ticketHandler.ListByEvent)

		public.GET("/tickets/:uuid", ticketHandler.GetByUUID)

		public.GET("/categories", categoryHandler.List)
		public.GET("/facilities", facilityHandler.List)
		public.GET("/banks", bankHandler.List)

		// Payment gateway webhook (called by external payment providers)
		public.POST("/payments/webhook", transactionHandler.HandleWebhook)
	}

	// Authenticated routes (valid JWT required)
	authed := v1.Group("")
	authed.Use(authMW.RequireAuth())
	{
		// Auth / User
		authed.POST("/auth/logout", placeholderLogout)
		authed.GET("/users/me", userHandler.GetProfile)
		authed.PUT("/users/me", userHandler.UpdateProfile)
		authed.GET("/users/me/events", participantHandler.ListMyEvents)

		// Organizer profile
		authed.POST("/organizers", organizerHandler.Onboard)
		authed.GET("/organizers/me", organizerHandler.GetMyOrganizer)
		authed.GET("/organizers/:uuid", organizerHandler.GetByUUID)
		authed.PUT("/organizers/:uuid", organizerHandler.Update)

		// Event management (organizer-scoped writes)
		authed.POST("/events", middleware.RequireRole(constants.RoleOrganizer), eventHandler.Create)
		authed.PUT("/events/:uuid", middleware.RequireRole(constants.RoleOrganizer), eventHandler.Update)
		authed.POST("/events/:uuid/banner", middleware.RequireRole(constants.RoleOrganizer), eventHandler.UploadBanner)
		authed.PUT("/events/:uuid/publish", middleware.RequireRole(constants.RoleOrganizer), eventHandler.Publish)
		authed.PUT("/events/:uuid/cancel", middleware.RequireRole(constants.RoleOrganizer), eventHandler.Cancel)
		authed.PUT("/events/:uuid/complete", middleware.RequireRole(constants.RoleOrganizer), eventHandler.Complete)

		// Ticket management (organizer-scoped)
		authed.POST("/events/:uuid/tickets", middleware.RequireRole(constants.RoleOrganizer), ticketHandler.Create)
		authed.PUT("/tickets/:uuid", middleware.RequireRole(constants.RoleOrganizer), ticketHandler.Update)

		// Participant registration (participant-scoped)
		authed.POST("/events/:uuid/register", middleware.RequireRole(constants.RoleParticipant), participantHandler.Register)
		authed.GET("/participants/:uuid", participantHandler.GetByUUID)
		authed.PUT("/participants/:uuid/cancel", middleware.RequireRole(constants.RoleParticipant), participantHandler.Cancel)

		// Payments & Transactions
		authed.POST("/payments/create", transactionHandler.Create)
		authed.GET("/transactions/:uuid", transactionHandler.GetByUUID)
		authed.GET("/transactions", transactionHandler.List)

		// Refunds
		authed.POST("/refunds", refundHandler.Request)
		authed.GET("/refunds/:uuid", refundHandler.GetByUUID)
		authed.GET("/refunds", refundHandler.List)

		// Support tickets
		authed.POST("/support-tickets", supportTicketHandler.Create)
		authed.GET("/support-tickets/:uuid", supportTicketHandler.GetByUUID)
		authed.GET("/support-tickets", supportTicketHandler.List)
		authed.PUT("/support-tickets/:uuid", supportTicketHandler.UpdateStatus)
	}

	// Organizer-only routes
	organizer := v1.Group("")
	organizer.Use(authMW.RequireAuth(), middleware.RequireRole(constants.RoleOrganizer))
	{
		organizer.GET("/events/:uuid/participants", participantHandler.ListByEvent)
		organizer.POST("/events/:uuid/checkin", checkinHandler.CheckIn)
		organizer.GET("/events/:uuid/checkins", checkinHandler.ListByEvent)
	}

	// Admin-only routes
	admin := v1.Group("")
	admin.Use(authMW.RequireAuth(), middleware.RequireRole(constants.RoleAdmin))
	{
		// Organizer moderation
		admin.GET("/organizers", organizerHandler.List)
		admin.PUT("/organizers/:uuid/approve", organizerHandler.Approve)
		admin.PUT("/organizers/:uuid/reject", organizerHandler.Reject)

		// Settlement management
		admin.GET("/settlements", settlementHandler.List)
		admin.GET("/settlements/:uuid", settlementHandler.GetByUUID)
		admin.POST("/settlements/:uuid/process", settlementHandler.Process)
		admin.POST("/settlements/:uuid/complete", settlementHandler.Complete)
		admin.POST("/settlements/:uuid/hold", settlementHandler.Hold)

		// Refund moderation
		admin.PUT("/refunds/:uuid/approve", refundHandler.Approve)
		admin.PUT("/refunds/:uuid/reject", refundHandler.Reject)

		// Category management
		admin.POST("/categories", categoryHandler.Create)

		// Facility management
		admin.POST("/facilities", facilityHandler.Create)
	}

	return r
}

// placeholderLogout is a temporary handler for the logout endpoint.
// A full implementation would invalidate the token via a blocklist or Redis store.
func placeholderLogout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "logout successful",
	})
}
