package database

import (
	"context"
	"log"
	"os"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/go-redis/redis/v8"
	"google.golang.org/api/option"
)

type Database struct {
	Firestore *firestore.Client
	Redis     *redis.Client
	ctx       context.Context
}

type Config struct {
	ProjectID              string
	FirestoreCredentials   string
	RedisAddr              string
	RedisPassword          string
	RedisDB                int
	UseEmulator            bool
	FirestoreEmulatorHost  string
}

func Initialize() (*Database, error) {
	config := getConfigFromEnv()

	ctx := context.Background()

	// Initialize Firestore
	firestoreClient, err := initFirestore(ctx, config)
	if err != nil {
		return nil, err
	}

	// Initialize Redis
	redisClient, err := initRedis(config)
	if err != nil {
		log.Printf("Warning: Redis initialization failed: %v. Continuing without cache.", err)
		redisClient = nil
	}

	return &Database{
		Firestore: firestoreClient,
		Redis:     redisClient,
		ctx:       ctx,
	}, nil
}

func getConfigFromEnv() Config {
	return Config{
		ProjectID:              getEnvOrDefault("GOOGLE_CLOUD_PROJECT", "coding-village-builder"),
		FirestoreCredentials:   os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"),
		RedisAddr:              getEnvOrDefault("REDIS_ADDR", "localhost:6379"),
		RedisPassword:          os.Getenv("REDIS_PASSWORD"),
		RedisDB:                0,
		UseEmulator:            os.Getenv("FIRESTORE_EMULATOR_HOST") != "",
		FirestoreEmulatorHost:  os.Getenv("FIRESTORE_EMULATOR_HOST"),
	}
}

func initFirestore(ctx context.Context, config Config) (*firestore.Client, error) {
	var client *firestore.Client
	var err error

	if config.UseEmulator {
		log.Printf("Using Firestore emulator at %s", config.FirestoreEmulatorHost)
		client, err = firestore.NewClient(ctx, config.ProjectID)
	} else if config.FirestoreCredentials != "" {
		client, err = firestore.NewClient(ctx, config.ProjectID, option.WithCredentialsFile(config.FirestoreCredentials))
	} else {
		// Use default credentials (for Cloud Run, etc.)
		client, err = firestore.NewClient(ctx, config.ProjectID)
	}

	if err != nil {
		return nil, err
	}

	log.Printf("Firestore client initialized for project: %s", config.ProjectID)
	return client, nil
}

func initRedis(config Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     config.RedisAddr,
		Password: config.RedisPassword,
		DB:       config.RedisDB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		PoolTimeout:  30 * time.Second,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, err
	}

	log.Printf("Redis client initialized at %s", config.RedisAddr)
	return client, nil
}

func (db *Database) Close() error {
	var firestoreErr, redisErr error

	if db.Firestore != nil {
		firestoreErr = db.Firestore.Close()
	}

	if db.Redis != nil {
		redisErr = db.Redis.Close()
	}

	if firestoreErr != nil {
		return firestoreErr
	}
	return redisErr
}

func (db *Database) GetContext() context.Context {
	return db.ctx
}

func (db *Database) IsRedisAvailable() bool {
	return db.Redis != nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}