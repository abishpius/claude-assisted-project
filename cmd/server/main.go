package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"coding-village-builder/internal/api"
	"coding-village-builder/internal/database"

	"github.com/gin-gonic/gin"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize database connections
	db, err := database.Initialize()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Setup Gin router
	router := gin.Default()

	// Setup API routes
	api.SetupRoutes(router, db)

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"service": "coding-village-builder",
		})
	})

	fmt.Printf("Server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}