package auth

import (
	"errors"
	"time"

	"coding-village-builder/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserExists        = errors.New("user already exists")
	ErrInvalidToken      = errors.New("invalid token")
	ErrTokenExpired      = errors.New("token expired")
)

type AuthService struct {
	jwtSecret   []byte
	tokenExpiry time.Duration
}

type Claims struct {
	UserID   uuid.UUID `json:"user_id"`
	Username string    `json:"username"`
	jwt.RegisteredClaims
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type AuthResponse struct {
	Token     string        `json:"token"`
	ExpiresAt time.Time     `json:"expires_at"`
	Player    models.Player `json:"player"`
}

func NewAuthService(jwtSecret string, tokenExpiry time.Duration) *AuthService {
	return &AuthService{
		jwtSecret:   []byte(jwtSecret),
		tokenExpiry: tokenExpiry,
	}
}

func (a *AuthService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func (a *AuthService) CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func (a *AuthService) GenerateToken(player models.Player) (string, time.Time, error) {
	expirationTime := time.Now().Add(a.tokenExpiry)

	claims := &Claims{
		UserID:   player.ID,
		Username: player.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Subject:   player.ID.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(a.jwtSecret)

	return tokenString, expirationTime, err
}

func (a *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return a.jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, ErrTokenExpired
	}

	return claims, nil
}

func (a *AuthService) RefreshToken(tokenString string) (string, time.Time, error) {
	claims, err := a.ValidateToken(tokenString)
	if err != nil {
		return "", time.Time{}, err
	}

	// Check if token is close to expiry (within 30 minutes)
	if time.Until(claims.ExpiresAt.Time) > 30*time.Minute {
		return tokenString, claims.ExpiresAt.Time, nil
	}

	// Generate new token
	player := models.Player{
		ID:       claims.UserID,
		Username: claims.Username,
	}

	return a.GenerateToken(player)
}

func CreateNewPlayer(req RegisterRequest) models.Player {
	now := time.Now()
	playerID := uuid.New()
	villageID := uuid.New()

	return models.Player{
		ID:           playerID,
		Username:     req.Username,
		Email:        req.Email,
		CreatedAt:    now,
		UpdatedAt:    now,
		Level:        1,
		TotalXP:      0,
		CurrentXP:    0,
		XPToNextLevel: 100,
		ChallengesCompleted: 0,
		TotalLinesOfCode:    0,
		HighestDifficultyBeaten: string(models.DifficultyBeginner),
		VillageID:    villageID,
	}
}

func CreateNewVillage(playerID uuid.UUID, villageName string) models.Village {
	now := time.Now()
	villageID := uuid.New()

	return models.Village{
		ID:        villageID,
		PlayerID:  playerID,
		Name:      villageName,
		Level:     1,
		CreatedAt: now,
		UpdatedAt: now,
		Resources: models.Resources{
			Wood:   100,
			Stone:  50,
			Gold:   200,
			Food:   100,
			Energy: 10,
		},
		Buildings:      []models.Building{},
		DefenseLevel:   1,
		Troops:         []models.Troop{},
		Population:     10,
		Happiness:      75,
		ProductionRate: 1.0,
		CanBeRaided:    false, // New players get raid protection
		RaidProtection: true,
	}
}