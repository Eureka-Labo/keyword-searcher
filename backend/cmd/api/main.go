package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"keyword-rank-tracker/internal/handler"
	"keyword-rank-tracker/internal/middleware"
	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/internal/service"
	dataforseo "keyword-rank-tracker/pkg/dataforseo"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// Load .env file from project root (parent of backend directory)
	envPath := filepath.Join("..", "..", ".env")
	if err := godotenv.Load(envPath); err != nil {
		// Try loading from current directory (for local development)
		if err := godotenv.Load(".env"); err != nil {
			log.Println("⚠️  No .env file found, using system environment variables")
		} else {
			log.Println("✅ Loaded .env file from current directory")
		}
	} else {
		log.Println("✅ Loaded .env file from project root")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgresql://krt_user:krt_password@localhost:5432/keywordtracker?sslmode=disable"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-change-in-production"
	}

	adminSecret := os.Getenv("JWT_ADMIN_SECRET")
	if adminSecret == "" {
		adminSecret = "default-admin-secret-change-in-production"
	}

	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	location, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		log.Fatal("Failed to load JST timezone:", err)
	}
	time.Local = location

	userRepo := repository.NewUserRepository(db)
	adminRepo := repository.NewAdminUserRepository(db)
	keywordRepo := repository.NewKeywordRepository(db)
	groupRepo := repository.NewKeywordGroupRepository(db)
	trackingRepo := repository.NewSearchTrackingRepository(db)
	volumeHistoryRepo := repository.NewSearchVolumeHistoryRepository(db)
	targetKeywordRepo := repository.NewTargetKeywordRepository(db)

	// Initialize DataForSEO client
	var dataforseoClient *dataforseo.DataForSEOClient
	if os.Getenv("DATAFORSEO_LOGIN") != "" {
		var err error
		dataforseoClient, err = dataforseo.NewDataForSEOClient()
		if err != nil {
			log.Printf("⚠️  Failed to initialize DataForSEO client: %v", err)
		} else {
			log.Println("✅ DataForSEO client initialized")
		}
	}

	authService := service.NewAuthService(userRepo, adminRepo, jwtSecret, adminSecret)
	keywordService := service.NewKeywordService(keywordRepo)
	groupService := service.NewKeywordGroupService(groupRepo, volumeHistoryRepo, dataforseoClient)
	targetKeywordService := service.NewTargetKeywordService(targetKeywordRepo, groupRepo, dataforseoClient)

	authHandler := handler.NewAuthHandler(authService)
	keywordHandler := handler.NewKeywordHandler(keywordService)
	groupHandler := handler.NewKeywordGroupHandler(groupService)
	targetKeywordHandler := handler.NewTargetKeywordHandler(targetKeywordService)
	reportHandler := handler.NewReportHandler(keywordRepo)
	suggestionHandler := handler.NewSuggestionHandler()
	trackingHandler := handler.NewSearchTrackingHandler(trackingRepo)

	r := gin.Default()
	r.Use(corsMiddleware())

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/admin/login", authHandler.AdminLogin)
		}

		keywords := api.Group("/keywords")
		keywords.Use(middleware.AuthMiddleware(jwtSecret))
		{
			keywords.POST("", keywordHandler.Create)
			keywords.GET("", keywordHandler.List)
			keywords.GET("/:id", keywordHandler.Get)
			keywords.PUT("/:id", keywordHandler.Update)
			keywords.DELETE("/:id", keywordHandler.Delete)
			keywords.GET("/:id/rankings", keywordHandler.GetRankings)
			keywords.GET("/:id/report/pdf", reportHandler.GeneratePDF)
			keywords.GET("/:id/report/excel", reportHandler.GenerateExcel)
		}

		// Keyword Groups (new system)
		groups := api.Group("/keyword-groups")
		groups.Use(middleware.AuthMiddleware(jwtSecret))
		{
			groups.POST("", groupHandler.Create)
			groups.GET("", groupHandler.List)
			groups.GET("/:id", groupHandler.Get)
			groups.PUT("/:id", groupHandler.Update)
			groups.DELETE("/:id", groupHandler.Delete)
			groups.POST("/:id/variations", groupHandler.AddVariation)
			groups.PUT("/:id/variations/:variationId", groupHandler.UpdateVariation)
			groups.DELETE("/:id/variations/:variationId", groupHandler.DeleteVariation)
			groups.GET("/:id/variations/:variationId/rankings", groupHandler.GetRankings)
			groups.POST("/:id/refresh-volume", groupHandler.RefreshSearchVolume)
			groups.GET("/:id/search-history", trackingHandler.GetGroupSearchHistory)
		}

		// Target Keywords (for combined keyword tracking)
		targetKeywords := api.Group("/target-keywords")
		targetKeywords.Use(middleware.AuthMiddleware(jwtSecret))
		{
			targetKeywords.POST("", targetKeywordHandler.Create)
			targetKeywords.GET("", targetKeywordHandler.List)
			targetKeywords.GET("/group/:groupId", targetKeywordHandler.ListByGroup)
			targetKeywords.GET("/:id", targetKeywordHandler.Get)
			targetKeywords.PUT("/:id", targetKeywordHandler.Update)
			targetKeywords.DELETE("/:id", targetKeywordHandler.Delete)
			targetKeywords.POST("/:id/subscribe", targetKeywordHandler.Subscribe)
			targetKeywords.POST("/:id/unsubscribe", targetKeywordHandler.Unsubscribe)
			targetKeywords.GET("/:id/ranks", targetKeywordHandler.GetRankHistory)
			targetKeywords.GET("/:id/autocomplete", targetKeywordHandler.GetAutocompleteHistory)
		}

		// Suggestions API (no auth required for autocomplete)
		api.GET("/suggestions", suggestionHandler.GetSuggestions)
		api.GET("/suggestions/google", suggestionHandler.GetGoogleSuggestions)
		api.GET("/suggestions/yahoo", suggestionHandler.GetYahooSuggestions)

		// Search Tracking API
		api.GET("/search-tracking/stats", trackingHandler.GetStats)
		api.GET("/search-tracking/sessions", trackingHandler.GetRecentSessions)
		api.GET("/search-tracking/sessions/running", trackingHandler.GetRunningSessions)
		api.GET("/search-tracking/sessions/:sessionId/attempts", trackingHandler.GetSessionAttempts)

		// OAuth callback (no auth required)
		api.GET("/oauth/callback", handler.NewOAuthHandler().HandleCallback)
	}

	// Serve screenshots statically
	r.Static("/screenshots", "./screenshots")

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	// Read allowed origins from environment variable (comma-separated)
	// Default to localhost for development
	allowedOriginsStr := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOriginsStr == "" {
		allowedOriginsStr = "http://localhost:5173,http://localhost:3000"
	}

	allowedOrigins := make(map[string]bool)
	for _, origin := range strings.Split(allowedOriginsStr, ",") {
		allowedOrigins[strings.TrimSpace(origin)] = true
	}

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Check if origin is allowed
		if allowedOrigins[origin] {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		}

		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
