package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/northstarz/leadgen/internal/config"
	"github.com/northstarz/leadgen/internal/handlers"
	"github.com/northstarz/leadgen/internal/middleware"
	"github.com/northstarz/leadgen/internal/services"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// CORS — allow frontend
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:3001", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// Init services
	clay := services.NewClayService(cfg.ClayWebhookURL)
	instantly := services.NewInstantlyService(cfg.InstantlyAPIKey)
	slack := services.NewSlackService(cfg.SlackWebhookURL)
	hubspot := services.NewHubSpotService(cfg.HubSpotAPIKey)
	_ = cfg.SignalHireAPIKey // retained in config but no longer used in flow
	aiScorer := services.NewAIScorerService(cfg.AnthropicAPIKey)
	aiEnricher := services.NewAIEnricherService(aiScorer)
	resend := services.NewResendService(cfg.ResendAPIKey)
	_ = services.NewPhantombusterService(cfg.PhantombusterAPIKey)

	// Init handlers
	authH := handlers.NewAuthHandler(db, cfg.JWTSecret)
	leadsH := handlers.NewLeadsHandler(db, aiScorer, clay, aiEnricher)
	importH := handlers.NewImportHandler(db, aiScorer)
	emailsH := handlers.NewEmailsHandler(db, clay, instantly, resend, cfg.InstantlyCampaignID, cfg.CalendlyURL)
	repliesH := handlers.NewRepliesHandler(db, slack, hubspot, instantly, resend, cfg.CalendlyURL)
	analyticsH := handlers.NewAnalyticsHandler(db)
	bookingsH := handlers.NewBookingsHandler(db)
	campaignsH := handlers.NewCampaignsHandler(db)

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "northstarz-leadgen"})
	})

	// Auth routes (public)
	auth := r.Group("/api/auth")
	{
		auth.POST("/login", authH.Login)
	}

	// Protected API routes
	api := r.Group("/api")
	api.Use(middleware.AuthRequired(cfg.JWTSecret))
	{
		api.GET("/auth/me", authH.Me)

		// Leads
		leads := api.Group("/leads")
		{
			leads.GET("", leadsH.List)
			leads.GET("/stats", leadsH.Stats)
			leads.GET("/batches", leadsH.Batches)
			leads.GET("/review-queue", leadsH.ReviewQueue)
			leads.POST("/rescore", leadsH.Rescore)
			leads.POST("/push-to-clay", leadsH.PushToClay)
			leads.POST("/ai-enrich", leadsH.AIEnrich)
			leads.POST("/test-lead", leadsH.AddTestLead)
			leads.GET("/:id", leadsH.Get)
			leads.PATCH("/:id", leadsH.Update)
			leads.POST("/bulk", leadsH.BulkAction)
			leads.POST("/import-csv", importH.ImportCSV)

			// Email generation per lead
			leads.GET("/:id/emails", emailsH.GetForLead)
			leads.POST("/:id/emails/generate", emailsH.Generate)
		}

		// Emails
		emails := api.Group("/emails")
		{
			emails.GET("/sent", emailsH.ListSent)
			emails.PATCH("/:id/approve", emailsH.Approve)
			emails.POST("/:id/resend", emailsH.Resend)
			emails.POST("/:id/send", emailsH.Send)
			emails.PATCH("/:id", emailsH.Update)
		}

		// Send Calendly link directly to a lead via Resend
		leads.POST("/:id/send-calendly", emailsH.SendCalendlyLink)

		// Replies (inbox)
		replies := api.Group("/replies")
		{
			replies.GET("", repliesH.List)
			replies.GET("/:id", repliesH.Get)
			replies.POST("/:id/classify", repliesH.Classify)
			replies.POST("/:id/handle", repliesH.Handle)
			replies.POST("/:id/respond", repliesH.Respond)
			replies.POST("/simulate", repliesH.SimulateReply)
		}

		// Analytics
		analytics := api.Group("/analytics")
		{
			analytics.GET("/funnel", analyticsH.Funnel)
			analytics.GET("/metrics", analyticsH.Metrics)
			analytics.GET("/timeline", analyticsH.Timeline)
		}

		// Bookings
		bookings := api.Group("/bookings")
		{
			bookings.GET("", bookingsH.List)
			bookings.GET("/:id", bookingsH.Get)
			bookings.PATCH("/:id/status", bookingsH.UpdateStatus)
		}

		// Campaigns
		campaigns := api.Group("/campaigns")
		{
			campaigns.GET("", campaignsH.List)
			campaigns.GET("/:id", campaignsH.Get)
			campaigns.POST("", campaignsH.Create)
			campaigns.POST("/:id/launch", campaignsH.Launch)
			campaigns.POST("/:id/pause", campaignsH.Pause)
		}
	}

	// Webhooks (no auth — secured by shared secret in prod)
	webhooks := r.Group("/webhooks")
	{
		webhooks.POST("/phantombuster", handlers.PhantombusterWebhook(db, clay, aiScorer, aiEnricher))
		webhooks.POST("/phantombuster-direct", handlers.PhantombusterDirectWebhook(db, clay, aiScorer, aiEnricher))
		webhooks.POST("/clay", handlers.ClayWebhook(db, aiScorer))
		webhooks.POST("/instantly", handlers.InstantlyWebhook(db, repliesH))
		webhooks.POST("/calendly", handlers.CalendlyWebhook(db, slack))
		webhooks.POST("/hubspot", handlers.HubSpotWebhook(db))
	}

	// Integration status endpoint (admin only)
	api.GET("/integrations/status", handlers.IntegrationsStatus(cfg))

	return r
}
