package api

import (
	"os"
	"time"

	"coding-village-builder/internal/auth"
	"coding-village-builder/internal/database"

	"github.com/gin-gonic/gin"
)

type API struct {
	DB                *database.Database
	AuthService       *auth.AuthService
	PlayerRepo        *database.PlayerRepository
	VillageRepo       *database.VillageRepository
}

func SetupRoutes(router *gin.Engine, db *database.Database) {
	// Initialize services
	authService := auth.NewAuthService(
		getEnvOrDefault("JWT_SECRET", "your-secret-key-change-in-production"),
		24*time.Hour, // Token expiry
	)

	playerRepo := database.NewPlayerRepository(db)
	villageRepo := database.NewVillageRepository(db)

	api := &API{
		DB:          db,
		AuthService: authService,
		PlayerRepo:  playerRepo,
		VillageRepo: villageRepo,
	}

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// API version group
	v1 := router.Group("/api/v1")

	// Public routes
	authRoutes := v1.Group("/auth")
	{
		authRoutes.POST("/register", api.Register)
		authRoutes.POST("/login", api.Login)
		authRoutes.POST("/refresh", api.RefreshToken)
	}

	// Protected routes
	protected := v1.Group("/")
	protected.Use(auth.AuthMiddleware(authService))
	{
		// Player routes
		playerRoutes := protected.Group("/player")
		{
			playerRoutes.GET("/profile", api.GetProfile)
			playerRoutes.PUT("/profile", api.UpdateProfile)
			playerRoutes.GET("/stats", api.GetPlayerStats)
		}

		// Village routes
		villageRoutes := protected.Group("/village")
		{
			villageRoutes.GET("/", api.GetVillage)
			villageRoutes.PUT("/", api.UpdateVillage)
			villageRoutes.POST("/buildings", api.BuildStructure)
			villageRoutes.PUT("/buildings/:id", api.UpgradeBuilding)
			villageRoutes.POST("/troops", api.TrainTroop)
			villageRoutes.GET("/raids/available", api.GetRaidTargets)
		}

		// Challenge routes
		challengeRoutes := protected.Group("/challenges")
		{
			challengeRoutes.GET("/", api.GetChallenges)
			challengeRoutes.GET("/:id", api.GetChallenge)
			challengeRoutes.POST("/:id/submit", api.SubmitSolution)
			challengeRoutes.GET("/:id/submissions", api.GetSubmissions)
		}

		// Game routes
		gameRoutes := protected.Group("/game")
		{
			gameRoutes.POST("/collect-resources", api.CollectResources)
			gameRoutes.GET("/leaderboard", api.GetLeaderboard)
		}
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}