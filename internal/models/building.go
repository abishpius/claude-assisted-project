package models

import (
	"time"

	"github.com/google/uuid"
)

type BuildingType string

const (
	BuildingTypeLumberMill    BuildingType = "lumber_mill"
	BuildingTypeQuarry        BuildingType = "quarry"
	BuildingTypeMine          BuildingType = "mine"
	BuildingTypeFarm          BuildingType = "farm"
	BuildingTypeHouse         BuildingType = "house"
	BuildingTypeBarracks      BuildingType = "barracks"
	BuildingTypeWall          BuildingType = "wall"
	BuildingTypeTower         BuildingType = "tower"
	BuildingTypeLibrary       BuildingType = "library"
	BuildingTypeCodeLab       BuildingType = "code_lab"
	BuildingTypeDataCenter    BuildingType = "data_center"
)

type Building struct {
	ID        uuid.UUID    `json:"id" firestore:"id"`
	VillageID uuid.UUID    `json:"village_id" firestore:"village_id"`
	Type      BuildingType `json:"type" firestore:"type"`
	Level     int          `json:"level" firestore:"level"`
	Position  Position     `json:"position" firestore:"position"`
	CreatedAt time.Time    `json:"created_at" firestore:"created_at"`
	UpdatedAt time.Time    `json:"updated_at" firestore:"updated_at"`

	// Building Stats
	ProductionRate float64 `json:"production_rate" firestore:"production_rate"`
	DefenseValue   int     `json:"defense_value" firestore:"defense_value"`
	Capacity       int     `json:"capacity" firestore:"capacity"`

	// Upgrade Status
	IsUpgrading    bool      `json:"is_upgrading" firestore:"is_upgrading"`
	UpgradeEndTime time.Time `json:"upgrade_end_time" firestore:"upgrade_end_time"`
}

type Position struct {
	X int `json:"x" firestore:"x"`
	Y int `json:"y" firestore:"y"`
}

type BuildingTemplate struct {
	Type        BuildingType `json:"type"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	MaxLevel    int          `json:"max_level"`

	// Costs per level
	BuildCost    map[int]Resources `json:"build_cost"`
	UpgradeCost  map[int]Resources `json:"upgrade_cost"`

	// Benefits per level
	Production   map[int]float64 `json:"production"`
	Defense      map[int]int     `json:"defense"`
	Capacity     map[int]int     `json:"capacity"`

	// Requirements
	RequiredLevel     int                  `json:"required_level"`
	RequiredBuildings map[BuildingType]int `json:"required_buildings"`
}

func GetBuildingTemplates() map[BuildingType]BuildingTemplate {
	return map[BuildingType]BuildingTemplate{
		BuildingTypeLumberMill: {
			Type:        BuildingTypeLumberMill,
			Name:        "Lumber Mill",
			Description: "Produces wood for construction",
			MaxLevel:    10,
			BuildCost: map[int]Resources{
				1: {Gold: 100, Stone: 50},
			},
			UpgradeCost: map[int]Resources{
				2: {Gold: 200, Stone: 100, Wood: 50},
				3: {Gold: 400, Stone: 200, Wood: 100},
			},
			Production: map[int]float64{
				1: 10.0,
				2: 15.0,
				3: 22.0,
			},
		},
		BuildingTypeCodeLab: {
			Type:        BuildingTypeCodeLab,
			Name:        "Code Laboratory",
			Description: "Provides bonus XP for completed challenges",
			MaxLevel:    5,
			BuildCost: map[int]Resources{
				1: {Gold: 500, Stone: 200, Wood: 300, Energy: 50},
			},
			RequiredLevel: 5,
			RequiredBuildings: map[BuildingType]int{
				BuildingTypeLibrary: 1,
			},
		},
		BuildingTypeBarracks: {
			Type:        BuildingTypeBarracks,
			Name:        "Barracks",
			Description: "Train troops for defense and raids",
			MaxLevel:    8,
			BuildCost: map[int]Resources{
				1: {Gold: 300, Stone: 200, Wood: 100},
			},
		},
	}
}