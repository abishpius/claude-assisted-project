package models

import (
	"time"

	"github.com/google/uuid"
)

type Player struct {
	ID           uuid.UUID `json:"id" firestore:"id"`
	Username     string    `json:"username" firestore:"username"`
	Email        string    `json:"email" firestore:"email"`
	PasswordHash string    `json:"-" firestore:"password_hash"`
	CreatedAt    time.Time `json:"created_at" firestore:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" firestore:"updated_at"`

	// Game Stats
	Level        int   `json:"level" firestore:"level"`
	TotalXP      int   `json:"total_xp" firestore:"total_xp"`
	CurrentXP    int   `json:"current_xp" firestore:"current_xp"`
	XPToNextLevel int  `json:"xp_to_next_level" firestore:"xp_to_next_level"`

	// Achievements
	ChallengesCompleted   int `json:"challenges_completed" firestore:"challenges_completed"`
	TotalLinesOfCode      int `json:"total_lines_of_code" firestore:"total_lines_of_code"`
	HighestDifficultyBeaten string `json:"highest_difficulty_beaten" firestore:"highest_difficulty_beaten"`

	// Village Reference
	VillageID uuid.UUID `json:"village_id" firestore:"village_id"`
}

type PlayerStats struct {
	PlayerID        uuid.UUID `json:"player_id" firestore:"player_id"`
	LanguageStats   map[string]int `json:"language_stats" firestore:"language_stats"` // Language -> challenges solved
	DifficultyStats map[string]int `json:"difficulty_stats" firestore:"difficulty_stats"` // Difficulty -> challenges solved
	WeeklyXP        int `json:"weekly_xp" firestore:"weekly_xp"`
	MonthlyXP       int `json:"monthly_xp" firestore:"monthly_xp"`
	LastActiveDate  time.Time `json:"last_active_date" firestore:"last_active_date"`
}