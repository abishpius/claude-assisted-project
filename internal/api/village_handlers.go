package api

import (
	"net/http"
	"time"

	"coding-village-builder/internal/auth"
	"coding-village-builder/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (a *API) GetVillage(c *gin.Context) {
	userID, exists := auth.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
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

	c.JSON(http.StatusOK, village)
}

func (a *API) UpdateVillage(c *gin.Context) {
	userID, exists := auth.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	var req struct {
		Name string `json:"name,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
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

	if req.Name != "" {
		village.Name = req.Name
	}

	if err := a.VillageRepo.Update(*village); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update village",
		})
		return
	}

	c.JSON(http.StatusOK, village)
}

func (a *API) BuildStructure(c *gin.Context) {
	userID, exists := auth.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	var req struct {
		Type     models.BuildingType `json:"type" binding:"required"`
		Position models.Position     `json:"position" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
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

	// Get building template
	templates := models.GetBuildingTemplates()
	template, exists := templates[req.Type]
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid building type",
		})
		return
	}

	// Check requirements
	player, err := a.PlayerRepo.GetByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Player not found",
		})
		return
	}

	if player.Level < template.RequiredLevel {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Player level too low",
			"required_level": template.RequiredLevel,
		})
		return
	}

	// Check required buildings
	for requiredType, requiredLevel := range template.RequiredBuildings {
		found := false
		for _, building := range village.Buildings {
			if building.Type == requiredType && building.Level >= requiredLevel {
				found = true
				break
			}
		}
		if !found {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Required building not found",
				"required_building": requiredType,
				"required_level": requiredLevel,
			})
			return
		}
	}

	// Check resources
	buildCost, exists := template.BuildCost[1]
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Building cost not configured",
		})
		return
	}

	if !village.Resources.CanAfford(buildCost) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Insufficient resources",
			"required": buildCost,
			"available": village.Resources,
		})
		return
	}

	// Create building
	now := time.Now()
	building := models.Building{
		ID:        uuid.New(),
		VillageID: village.ID,
		Type:      req.Type,
		Level:     1,
		Position:  req.Position,
		CreatedAt: now,
		UpdatedAt: now,
		ProductionRate: template.Production[1],
		DefenseValue:   template.Defense[1],
		Capacity:       template.Capacity[1],
	}

	// Subtract resources and add building in transaction
	if err := a.VillageRepo.SubtractResources(village.ID, buildCost); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to deduct resources",
		})
		return
	}

	if err := a.VillageRepo.AddBuilding(village.ID, building); err != nil {
		// Try to refund resources
		a.VillageRepo.AddResources(village.ID, buildCost)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Building constructed successfully",
		"building": building,
	})
}

func (a *API) UpgradeBuilding(c *gin.Context) {
	userID, exists := auth.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	buildingIDStr := c.Param("id")
	buildingID, err := uuid.Parse(buildingIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid building ID",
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

	// Find the building
	var building *models.Building
	for i, b := range village.Buildings {
		if b.ID == buildingID {
			building = &village.Buildings[i]
			break
		}
	}

	if building == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Building not found",
		})
		return
	}

	// Get building template
	templates := models.GetBuildingTemplates()
	template, exists := templates[building.Type]
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Building template not found",
		})
		return
	}

	// Check if building can be upgraded
	if building.Level >= template.MaxLevel {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Building already at maximum level",
		})
		return
	}

	nextLevel := building.Level + 1
	upgradeCost, exists := template.UpgradeCost[nextLevel]
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Upgrade cost not configured for this level",
		})
		return
	}

	if !village.Resources.CanAfford(upgradeCost) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Insufficient resources",
			"required": upgradeCost,
			"available": village.Resources,
		})
		return
	}

	// Perform upgrade
	building.Level = nextLevel
	building.ProductionRate = template.Production[nextLevel]
	building.DefenseValue = template.Defense[nextLevel]
	building.Capacity = template.Capacity[nextLevel]
	building.UpdatedAt = time.Now()

	// Subtract resources and update building
	if err := a.VillageRepo.SubtractResources(village.ID, upgradeCost); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to deduct resources",
		})
		return
	}

	if err := a.VillageRepo.UpdateBuilding(village.ID, *building); err != nil {
		// Try to refund resources
		a.VillageRepo.AddResources(village.ID, upgradeCost)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to upgrade building",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Building upgraded successfully",
		"building": building,
	})
}

func (a *API) TrainTroop(c *gin.Context) {
	userID, exists := auth.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	var req struct {
		Type  models.TroopType `json:"type" binding:"required"`
		Count int              `json:"count" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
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

	// Get troop template
	templates := models.GetTroopTemplates()
	template, exists := templates[req.Type]
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid troop type",
		})
		return
	}

	// Check requirements
	player, err := a.PlayerRepo.GetByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Player not found",
		})
		return
	}

	if player.Level < template.RequiredLevel {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Player level too low",
			"required_level": template.RequiredLevel,
		})
		return
	}

	// Check required buildings
	for requiredType, requiredLevel := range template.RequiredBuildings {
		found := false
		for _, building := range village.Buildings {
			if building.Type == requiredType && building.Level >= requiredLevel {
				found = true
				break
			}
		}
		if !found {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Required building not found",
				"required_building": requiredType,
				"required_level": requiredLevel,
			})
			return
		}
	}

	// Calculate total cost
	totalCost := models.Resources{
		Wood:   template.TrainCost.Wood * req.Count,
		Stone:  template.TrainCost.Stone * req.Count,
		Gold:   template.TrainCost.Gold * req.Count,
		Food:   template.TrainCost.Food * req.Count,
		Energy: template.TrainCost.Energy * req.Count,
	}

	if !village.Resources.CanAfford(totalCost) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Insufficient resources",
			"required": totalCost,
			"available": village.Resources,
		})
		return
	}

	// Create troop
	now := time.Now()
	troop := models.Troop{
		ID:        uuid.New(),
		VillageID: village.ID,
		Type:      req.Type,
		Count:     req.Count,
		Level:     1,
		CreatedAt: now,
		Attack:    template.BaseAttack,
		Defense:   template.BaseDefense,
		Health:    template.BaseHealth,
		Speed:     template.BaseSpeed,
	}

	// Subtract resources and add troop
	if err := a.VillageRepo.SubtractResources(village.ID, totalCost); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to deduct resources",
		})
		return
	}

	if err := a.VillageRepo.AddTroop(village.ID, troop); err != nil {
		// Try to refund resources
		a.VillageRepo.AddResources(village.ID, totalCost)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to train troop",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Troops trained successfully",
		"troop": troop,
	})
}

func (a *API) GetRaidTargets(c *gin.Context) {
	userID, exists := auth.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
		})
		return
	}

	villages, err := a.VillageRepo.GetRaidableVillages(userID, 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get raid targets",
		})
		return
	}

	// Remove sensitive information
	publicVillages := make([]gin.H, len(villages))
	for i, village := range villages {
		publicVillages[i] = gin.H{
			"id":            village.ID,
			"name":          village.Name,
			"level":         village.Level,
			"defense_level": village.DefenseLevel,
			"population":    village.Population,
			"building_count": len(village.Buildings),
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"raid_targets": publicVillages,
	})
}

func (a *API) CollectResources(c *gin.Context) {
	userID, exists := auth.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authentication required",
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

	// Calculate resource production based on buildings
	production := models.Resources{}
	for _, building := range village.Buildings {
		switch building.Type {
		case models.BuildingTypeLumberMill:
			production.Wood += int(building.ProductionRate * village.ProductionRate)
		case models.BuildingTypeQuarry:
			production.Stone += int(building.ProductionRate * village.ProductionRate)
		case models.BuildingTypeMine:
			production.Gold += int(building.ProductionRate * village.ProductionRate)
		case models.BuildingTypeFarm:
			production.Food += int(building.ProductionRate * village.ProductionRate)
		case models.BuildingTypeDataCenter:
			production.Energy += int(building.ProductionRate * village.ProductionRate)
		}
	}

	if err := a.VillageRepo.AddResources(village.ID, production); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to collect resources",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Resources collected successfully",
		"collected": production,
	})
}