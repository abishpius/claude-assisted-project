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
	VillagesCollection = "villages"
	VillageCacheExpiry = 15 * time.Minute
)

type VillageRepository struct {
	db *Database
}

func NewVillageRepository(db *Database) *VillageRepository {
	return &VillageRepository{db: db}
}

func (r *VillageRepository) Create(village models.Village) error {
	ctx := r.db.GetContext()

	_, err := r.db.Firestore.Collection(VillagesCollection).Doc(village.ID.String()).Set(ctx, village)
	if err != nil {
		return fmt.Errorf("failed to create village: %w", err)
	}

	r.cacheVillage(village)
	return nil
}

func (r *VillageRepository) GetByID(id uuid.UUID) (*models.Village, error) {
	// Try cache first
	if village := r.getVillageFromCache(id.String()); village != nil {
		return village, nil
	}

	ctx := r.db.GetContext()
	doc, err := r.db.Firestore.Collection(VillagesCollection).Doc(id.String()).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, fmt.Errorf("village not found")
		}
		return nil, fmt.Errorf("failed to get village: %w", err)
	}

	var village models.Village
	if err := doc.DataTo(&village); err != nil {
		return nil, fmt.Errorf("failed to unmarshal village: %w", err)
	}

	r.cacheVillage(village)
	return &village, nil
}

func (r *VillageRepository) GetByPlayerID(playerID uuid.UUID) (*models.Village, error) {
	ctx := r.db.GetContext()

	query := r.db.Firestore.Collection(VillagesCollection).Where("player_id", "==", playerID).Limit(1)
	docs, err := query.Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to query village by player ID: %w", err)
	}

	if len(docs) == 0 {
		return nil, fmt.Errorf("village not found for player")
	}

	var village models.Village
	if err := docs[0].DataTo(&village); err != nil {
		return nil, fmt.Errorf("failed to unmarshal village: %w", err)
	}

	r.cacheVillage(village)
	return &village, nil
}

func (r *VillageRepository) Update(village models.Village) error {
	ctx := r.db.GetContext()
	village.UpdatedAt = time.Now()

	_, err := r.db.Firestore.Collection(VillagesCollection).Doc(village.ID.String()).Set(ctx, village)
	if err != nil {
		return fmt.Errorf("failed to update village: %w", err)
	}

	r.cacheVillage(village)
	return nil
}

func (r *VillageRepository) AddResources(villageID uuid.UUID, resources models.Resources) error {
	ctx := r.db.GetContext()

	return r.db.Firestore.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRef := r.db.Firestore.Collection(VillagesCollection).Doc(villageID.String())
		doc, err := tx.Get(docRef)
		if err != nil {
			return err
		}

		var village models.Village
		if err := doc.DataTo(&village); err != nil {
			return err
		}

		village.Resources.Add(resources)
		village.UpdatedAt = time.Now()

		return tx.Set(docRef, village)
	})
}

func (r *VillageRepository) SubtractResources(villageID uuid.UUID, resources models.Resources) error {
	ctx := r.db.GetContext()

	return r.db.Firestore.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRef := r.db.Firestore.Collection(VillagesCollection).Doc(villageID.String())
		doc, err := tx.Get(docRef)
		if err != nil {
			return err
		}

		var village models.Village
		if err := doc.DataTo(&village); err != nil {
			return err
		}

		if !village.Resources.CanAfford(resources) {
			return fmt.Errorf("insufficient resources")
		}

		village.Resources.Subtract(resources)
		village.UpdatedAt = time.Now()

		return tx.Set(docRef, village)
	})
}

func (r *VillageRepository) AddBuilding(villageID uuid.UUID, building models.Building) error {
	ctx := r.db.GetContext()

	return r.db.Firestore.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRef := r.db.Firestore.Collection(VillagesCollection).Doc(villageID.String())
		doc, err := tx.Get(docRef)
		if err != nil {
			return err
		}

		var village models.Village
		if err := doc.DataTo(&village); err != nil {
			return err
		}

		// Check if position is occupied
		for _, existingBuilding := range village.Buildings {
			if existingBuilding.Position.X == building.Position.X &&
			   existingBuilding.Position.Y == building.Position.Y {
				return fmt.Errorf("position already occupied")
			}
		}

		village.Buildings = append(village.Buildings, building)
		village.UpdatedAt = time.Now()

		return tx.Set(docRef, village)
	})
}

func (r *VillageRepository) UpdateBuilding(villageID uuid.UUID, building models.Building) error {
	ctx := r.db.GetContext()

	return r.db.Firestore.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRef := r.db.Firestore.Collection(VillagesCollection).Doc(villageID.String())
		doc, err := tx.Get(docRef)
		if err != nil {
			return err
		}

		var village models.Village
		if err := doc.DataTo(&village); err != nil {
			return err
		}

		// Find and update the building
		found := false
		for i, existingBuilding := range village.Buildings {
			if existingBuilding.ID == building.ID {
				village.Buildings[i] = building
				found = true
				break
			}
		}

		if !found {
			return fmt.Errorf("building not found")
		}

		village.UpdatedAt = time.Now()
		return tx.Set(docRef, village)
	})
}

func (r *VillageRepository) AddTroop(villageID uuid.UUID, troop models.Troop) error {
	ctx := r.db.GetContext()

	return r.db.Firestore.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		docRef := r.db.Firestore.Collection(VillagesCollection).Doc(villageID.String())
		doc, err := tx.Get(docRef)
		if err != nil {
			return err
		}

		var village models.Village
		if err := doc.DataTo(&village); err != nil {
			return err
		}

		// Check if troop type already exists, if so, add to count
		found := false
		for i, existingTroop := range village.Troops {
			if existingTroop.Type == troop.Type {
				village.Troops[i].Count += troop.Count
				found = true
				break
			}
		}

		if !found {
			village.Troops = append(village.Troops, troop)
		}

		village.UpdatedAt = time.Now()
		return tx.Set(docRef, village)
	})
}

func (r *VillageRepository) GetRaidableVillages(excludePlayerID uuid.UUID, limit int) ([]models.Village, error) {
	ctx := r.db.GetContext()

	query := r.db.Firestore.Collection(VillagesCollection).
		Where("can_be_raided", "==", true).
		Where("raid_protection", "==", false).
		Where("player_id", "!=", excludePlayerID).
		Limit(limit)

	docs, err := query.Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to get raidable villages: %w", err)
	}

	villages := make([]models.Village, len(docs))
	for i, doc := range docs {
		if err := doc.DataTo(&villages[i]); err != nil {
			return nil, fmt.Errorf("failed to unmarshal village: %w", err)
		}
	}

	return villages, nil
}

// Cache methods
func (r *VillageRepository) cacheVillage(village models.Village) {
	if !r.db.IsRedisAvailable() {
		return
	}

	key := fmt.Sprintf("%svillage:%s", CacheKeyPrefix, village.ID.String())
	data, err := json.Marshal(village)
	if err != nil {
		return
	}

	r.db.Redis.Set(r.db.GetContext(), key, data, VillageCacheExpiry)
}

func (r *VillageRepository) getVillageFromCache(villageID string) *models.Village {
	if !r.db.IsRedisAvailable() {
		return nil
	}

	key := fmt.Sprintf("%svillage:%s", CacheKeyPrefix, villageID)
	data, err := r.db.Redis.Get(r.db.GetContext(), key).Result()
	if err == redis.Nil || err != nil {
		return nil
	}

	var village models.Village
	if err := json.Unmarshal([]byte(data), &village); err != nil {
		return nil
	}

	return &village
}