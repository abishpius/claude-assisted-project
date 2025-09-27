package models

import (
	"time"

	"github.com/google/uuid"
)

type Village struct {
	ID        uuid.UUID `json:"id" firestore:"id"`
	PlayerID  uuid.UUID `json:"player_id" firestore:"player_id"`
	Name      string    `json:"name" firestore:"name"`
	Level     int       `json:"level" firestore:"level"`
	CreatedAt time.Time `json:"created_at" firestore:"created_at"`
	UpdatedAt time.Time `json:"updated_at" firestore:"updated_at"`

	// Resources
	Resources Resources `json:"resources" firestore:"resources"`

	// Buildings
	Buildings []Building `json:"buildings" firestore:"buildings"`

	// Defense & Military
	DefenseLevel int     `json:"defense_level" firestore:"defense_level"`
	Troops       []Troop `json:"troops" firestore:"troops"`

	// Village Stats
	Population     int     `json:"population" firestore:"population"`
	Happiness      int     `json:"happiness" firestore:"happiness"`
	ProductionRate float64 `json:"production_rate" firestore:"production_rate"`

	// PvP Features (optional)
	CanBeRaided    bool      `json:"can_be_raided" firestore:"can_be_raided"`
	LastRaidedAt   time.Time `json:"last_raided_at" firestore:"last_raided_at"`
	RaidProtection bool      `json:"raid_protection" firestore:"raid_protection"`
}

type Resources struct {
	Wood   int `json:"wood" firestore:"wood"`
	Stone  int `json:"stone" firestore:"stone"`
	Gold   int `json:"gold" firestore:"gold"`
	Food   int `json:"food" firestore:"food"`
	Energy int `json:"energy" firestore:"energy"` // Special resource for advanced buildings
}

func (r *Resources) Add(other Resources) {
	r.Wood += other.Wood
	r.Stone += other.Stone
	r.Gold += other.Gold
	r.Food += other.Food
	r.Energy += other.Energy
}

func (r *Resources) Subtract(other Resources) bool {
	if r.Wood < other.Wood || r.Stone < other.Stone ||
	   r.Gold < other.Gold || r.Food < other.Food ||
	   r.Energy < other.Energy {
		return false // Not enough resources
	}

	r.Wood -= other.Wood
	r.Stone -= other.Stone
	r.Gold -= other.Gold
	r.Food -= other.Food
	r.Energy -= other.Energy
	return true
}

func (r *Resources) CanAfford(cost Resources) bool {
	return r.Wood >= cost.Wood && r.Stone >= cost.Stone &&
	       r.Gold >= cost.Gold && r.Food >= cost.Food &&
	       r.Energy >= cost.Energy
}