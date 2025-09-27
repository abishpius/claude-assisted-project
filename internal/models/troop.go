package models

import (
	"time"

	"github.com/google/uuid"
)

type TroopType string

const (
	TroopTypeWarrior   TroopType = "warrior"
	TroopTypeArcher    TroopType = "archer"
	TroopTypeKnight    TroopType = "knight"
	TroopTypeMage      TroopType = "mage"
	TroopTypeScout     TroopType = "scout"
	TroopTypeCoder     TroopType = "coder"     // Special troop: gains XP bonuses
	TroopTypeHacker    TroopType = "hacker"    // Special troop: good for raids
	TroopTypeDebugger  TroopType = "debugger"  // Special troop: finds weaknesses
)

type Troop struct {
	ID        uuid.UUID `json:"id" firestore:"id"`
	VillageID uuid.UUID `json:"village_id" firestore:"village_id"`
	Type      TroopType `json:"type" firestore:"type"`
	Count     int       `json:"count" firestore:"count"`
	Level     int       `json:"level" firestore:"level"`
	CreatedAt time.Time `json:"created_at" firestore:"created_at"`

	// Combat Stats
	Attack  int `json:"attack" firestore:"attack"`
	Defense int `json:"defense" firestore:"defense"`
	Health  int `json:"health" firestore:"health"`
	Speed   int `json:"speed" firestore:"speed"`

	// Training Status
	IsTraining     bool      `json:"is_training" firestore:"is_training"`
	TrainingEndTime time.Time `json:"training_end_time" firestore:"training_end_time"`
}

type TroopTemplate struct {
	Type         TroopType `json:"type"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	MaxLevel     int       `json:"max_level"`

	// Costs
	TrainCost    Resources `json:"train_cost"`
	TrainingTime int       `json:"training_time"` // seconds

	// Base Stats
	BaseAttack  int `json:"base_attack"`
	BaseDefense int `json:"base_defense"`
	BaseHealth  int `json:"base_health"`
	BaseSpeed   int `json:"base_speed"`

	// Special Abilities
	SpecialAbility string `json:"special_ability"`
	XPBonus        float64 `json:"xp_bonus"`

	// Requirements
	RequiredBuildings map[BuildingType]int `json:"required_buildings"`
	RequiredLevel     int                  `json:"required_level"`
}

func GetTroopTemplates() map[TroopType]TroopTemplate {
	return map[TroopType]TroopTemplate{
		TroopTypeWarrior: {
			Type:         TroopTypeWarrior,
			Name:         "Warrior",
			Description:  "Strong melee fighter",
			MaxLevel:     10,
			TrainCost:    Resources{Gold: 50, Food: 20},
			TrainingTime: 300, // 5 minutes
			BaseAttack:   15,
			BaseDefense:  10,
			BaseHealth:   100,
			BaseSpeed:    5,
			RequiredBuildings: map[BuildingType]int{
				BuildingTypeBarracks: 1,
			},
		},
		TroopTypeCoder: {
			Type:         TroopTypeCoder,
			Name:         "Coder",
			Description:  "Provides XP bonus when solving challenges",
			MaxLevel:     5,
			TrainCost:    Resources{Gold: 200, Energy: 50},
			TrainingTime: 1800, // 30 minutes
			BaseAttack:   5,
			BaseDefense:  5,
			BaseHealth:   50,
			BaseSpeed:    8,
			SpecialAbility: "xp_boost",
			XPBonus:        1.2, // 20% XP bonus
			RequiredBuildings: map[BuildingType]int{
				BuildingTypeCodeLab: 1,
			},
			RequiredLevel: 3,
		},
		TroopTypeHacker: {
			Type:         TroopTypeHacker,
			Name:         "Hacker",
			Description:  "Bypasses enemy defenses during raids",
			MaxLevel:     8,
			TrainCost:    Resources{Gold: 300, Energy: 100},
			TrainingTime: 3600, // 1 hour
			BaseAttack:   20,
			BaseDefense:  5,
			BaseHealth:   75,
			BaseSpeed:    10,
			SpecialAbility: "bypass_defense",
			RequiredBuildings: map[BuildingType]int{
				BuildingTypeCodeLab: 2,
			},
			RequiredLevel: 8,
		},
	}
}