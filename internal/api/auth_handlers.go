package api

import (
	"net/http"
	"strings"

	"coding-village-builder/internal/auth"
	"coding-village-builder/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (a *API) Register(c *gin.Context) {
	var req auth.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Validate input
	if len(strings.TrimSpace(req.Username)) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Username must be at least 3 characters long",
		})
		return
	}

	if len(req.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Password must be at least 6 characters long",
		})
		return
	}

	// Check if username exists
	if exists, err := a.PlayerRepo.UsernameExists(req.Username); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to check username availability",
		})
		return
	} else if exists {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Username already exists",
		})
		return
	}

	// Check if email exists
	if exists, err := a.PlayerRepo.EmailExists(req.Email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to check email availability",
		})
		return
	} else if exists {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Email already exists",
		})
		return
	}

	// Hash password
	hashedPassword, err := a.AuthService.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to process password",
		})
		return
	}

	// Create player
	player := auth.CreateNewPlayer(req)
	player.PasswordHash = hashedPassword

	if err := a.PlayerRepo.Create(player); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create player account",
		})
		return
	}

	// Create initial village
	villageName := req.Username + "'s Village"
	village := auth.CreateNewVillage(player.ID, villageName)

	if err := a.VillageRepo.Create(village); err != nil {
		// Rollback player creation if village creation fails
		a.PlayerRepo.Delete(player.ID)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create initial village",
		})
		return
	}

	// Generate JWT token
	token, expiresAt, err := a.AuthService.GenerateToken(player)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate authentication token",
		})
		return
	}

	// Remove password hash from response
	player.PasswordHash = ""

	c.JSON(http.StatusCreated, auth.AuthResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		Player:    player,
	})
}

func (a *API) Login(c *gin.Context) {
	var req auth.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
		})
		return
	}

	// Get player by username
	player, err := a.PlayerRepo.GetByUsername(req.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credentials",
		})
		return
	}

	// Check password
	if !a.AuthService.CheckPassword(req.Password, player.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credentials",
		})
		return
	}

	// Generate JWT token
	token, expiresAt, err := a.AuthService.GenerateToken(*player)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate authentication token",
		})
		return
	}

	// Remove password hash from response
	player.PasswordHash = ""

	c.JSON(http.StatusOK, auth.AuthResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		Player:    *player,
	})
}

func (a *API) RefreshToken(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
		})
		return
	}

	// Refresh token
	newToken, expiresAt, err := a.AuthService.RefreshToken(req.Token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Failed to refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      newToken,
		"expires_at": expiresAt,
	})
}

func (a *API) GetProfile(c *gin.Context) {
	userID, exists := auth.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	player, err := a.PlayerRepo.GetByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Player not found",
		})
		return
	}

	// Remove password hash from response
	player.PasswordHash = ""

	c.JSON(http.StatusOK, player)
}

func (a *API) UpdateProfile(c *gin.Context) {
	userID, exists := auth.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	var req struct {
		Username string `json:"username,omitempty"`
		Email    string `json:"email,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
		})
		return
	}

	player, err := a.PlayerRepo.GetByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Player not found",
		})
		return
	}

	// Update fields if provided
	if req.Username != "" && req.Username != player.Username {
		if exists, err := a.PlayerRepo.UsernameExists(req.Username); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to check username availability",
			})
			return
		} else if exists {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Username already exists",
			})
			return
		}
		player.Username = req.Username
	}

	if req.Email != "" && req.Email != player.Email {
		if exists, err := a.PlayerRepo.EmailExists(req.Email); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to check email availability",
			})
			return
		} else if exists {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Email already exists",
			})
			return
		}
		player.Email = req.Email
	}

	if err := a.PlayerRepo.Update(*player); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update profile",
		})
		return
	}

	// Remove password hash from response
	player.PasswordHash = ""

	c.JSON(http.StatusOK, player)
}

func (a *API) GetPlayerStats(c *gin.Context) {
	userID, exists := auth.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	player, err := a.PlayerRepo.GetByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Player not found",
		})
		return
	}

	village, err := a.VillageRepo.GetByPlayerID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Village not found",
		})
		return
	}

	stats := gin.H{
		"player_level":           player.Level,
		"total_xp":              player.TotalXP,
		"challenges_completed":   player.ChallengesCompleted,
		"total_lines_of_code":   player.TotalLinesOfCode,
		"highest_difficulty":    player.HighestDifficultyBeaten,
		"village_level":         village.Level,
		"village_population":    village.Population,
		"village_happiness":     village.Happiness,
		"building_count":        len(village.Buildings),
		"troop_count":          len(village.Troops),
		"resources":            village.Resources,
	}

	c.JSON(http.StatusOK, stats)
}