package database

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"coding-village-builder/internal/models"

	"cloud.google.com/go/firestore"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	PlayersCollection = "players"
	PlayerStatsCollection = "player_stats"
	CacheKeyPrefix    = "coding_village:"
	PlayerCacheExpiry = 30 * time.Minute
)

type PlayerRepository struct {
	db *Database
}

func NewPlayerRepository(db *Database) *PlayerRepository {
	return &PlayerRepository{db: db}
}

func (r *PlayerRepository) Create(player models.Player) error {
	ctx := r.db.GetContext()

	// Check if username already exists
	if exists, err := r.UsernameExists(player.Username); err != nil {
		return err
	} else if exists {
		return fmt.Errorf("username already exists")
	}

	// Check if email already exists
	if exists, err := r.EmailExists(player.Email); err != nil {
		return err
	} else if exists {
		return fmt.Errorf("email already exists")
	}

	// Create player in Firestore
	_, err := r.db.Firestore.Collection(PlayersCollection).Doc(player.ID.String()).Set(ctx, player)
	if err != nil {
		return fmt.Errorf("failed to create player: %w", err)
	}

	// Cache the player if Redis is available
	r.cachePlayer(player)

	return nil
}

func (r *PlayerRepository) GetByID(id uuid.UUID) (*models.Player, error) {
	// Try cache first
	if player := r.getPlayerFromCache(id.String()); player != nil {
		return player, nil
	}

	// Get from Firestore
	ctx := r.db.GetContext()
	doc, err := r.db.Firestore.Collection(PlayersCollection).Doc(id.String()).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, fmt.Errorf("player not found")
		}
		return nil, fmt.Errorf("failed to get player: %w", err)
	}

	var player models.Player
	if err := doc.DataTo(&player); err != nil {
		return nil, fmt.Errorf("failed to unmarshal player: %w", err)
	}

	// Cache the player
	r.cachePlayer(player)

	return &player, nil
}

func (r *PlayerRepository) GetByUsername(username string) (*models.Player, error) {
	ctx := r.db.GetContext()

	query := r.db.Firestore.Collection(PlayersCollection).Where("username", "==", username).Limit(1)
	docs, err := query.Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to query player by username: %w", err)
	}

	if len(docs) == 0 {
		return nil, fmt.Errorf("player not found")
	}

	var player models.Player
	if err := docs[0].DataTo(&player); err != nil {
		return nil, fmt.Errorf("failed to unmarshal player: %w", err)
	}

	return &player, nil
}

func (r *PlayerRepository) GetByEmail(email string) (*models.Player, error) {
	ctx := r.db.GetContext()

	query := r.db.Firestore.Collection(PlayersCollection).Where("email", "==", email).Limit(1)
	docs, err := query.Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to query player by email: %w", err)
	}

	if len(docs) == 0 {
		return nil, fmt.Errorf("player not found")
	}

	var player models.Player
	if err := docs[0].DataTo(&player); err != nil {
		return nil, fmt.Errorf("failed to unmarshal player: %w", err)
	}

	return &player, nil
}

func (r *PlayerRepository) Update(player models.Player) error {
	ctx := r.db.GetContext()
	player.UpdatedAt = time.Now()

	_, err := r.db.Firestore.Collection(PlayersCollection).Doc(player.ID.String()).Set(ctx, player)
	if err != nil {
		return fmt.Errorf("failed to update player: %w", err)
	}

	// Update cache
	r.cachePlayer(player)

	return nil
}

func (r *PlayerRepository) Delete(id uuid.UUID) error {
	ctx := r.db.GetContext()

	_, err := r.db.Firestore.Collection(PlayersCollection).Doc(id.String()).Delete(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete player: %w", err)
	}

	// Remove from cache
	r.removePlayerFromCache(id.String())

	return nil
}

func (r *PlayerRepository) UsernameExists(username string) (bool, error) {
	ctx := r.db.GetContext()

	query := r.db.Firestore.Collection(PlayersCollection).Where("username", "==", username).Limit(1)
	docs, err := query.Documents(ctx).GetAll()
	if err != nil {
		return false, fmt.Errorf("failed to check username existence: %w", err)
	}

	return len(docs) > 0, nil
}

func (r *PlayerRepository) EmailExists(email string) (bool, error) {
	ctx := r.db.GetContext()

	query := r.db.Firestore.Collection(PlayersCollection).Where("email", "==", email).Limit(1)
	docs, err := query.Documents(ctx).GetAll()
	if err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}

	return len(docs) > 0, nil
}

func (r *PlayerRepository) AddXP(playerID uuid.UUID, xp int) error {
	ctx := r.db.GetContext()

	return r.db.Firestore.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRef := r.db.Firestore.Collection(PlayersCollection).Doc(playerID.String())
		doc, err := tx.Get(docRef)
		if err != nil {
			return err
		}

		var player models.Player
		if err := doc.DataTo(&player); err != nil {
			return err
		}

		// Add XP and check for level up
		player.CurrentXP += xp
		player.TotalXP += xp

		// Level up logic
		for player.CurrentXP >= player.XPToNextLevel {
			player.CurrentXP -= player.XPToNextLevel
			player.Level++
			player.XPToNextLevel = calculateXPToNextLevel(player.Level)
		}

		player.UpdatedAt = time.Now()

		return tx.Set(docRef, player)
	})
}

func calculateXPToNextLevel(level int) int {
	// XP required increases exponentially
	return 100 + (level-1)*50 + (level-1)*(level-1)*10
}

// Cache methods
func (r *PlayerRepository) cachePlayer(player models.Player) {
	if !r.db.IsRedisAvailable() {
		return
	}

	key := fmt.Sprintf("%splayer:%s", CacheKeyPrefix, player.ID.String())
	data, err := json.Marshal(player)
	if err != nil {
		return
	}

	r.db.Redis.Set(r.db.GetContext(), key, data, PlayerCacheExpiry)
}

func (r *PlayerRepository) getPlayerFromCache(playerID string) *models.Player {
	if !r.db.IsRedisAvailable() {
		return nil
	}

	key := fmt.Sprintf("%splayer:%s", CacheKeyPrefix, playerID)
	data, err := r.db.Redis.Get(r.db.GetContext(), key).Result()
	if err == redis.Nil || err != nil {
		return nil
	}

	var player models.Player
	if err := json.Unmarshal([]byte(data), &player); err != nil {
		return nil
	}

	return &player
}

func (r *PlayerRepository) removePlayerFromCache(playerID string) {
	if !r.db.IsRedisAvailable() {
		return
	}

	key := fmt.Sprintf("%splayer:%s", CacheKeyPrefix, playerID)
	r.db.Redis.Del(r.db.GetContext(), key)
}