package models

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	_redis "github.com/go-redis/redis/v7"
	jwt "github.com/golang-jwt/jwt/v4"
	uuid "github.com/google/uuid"
)

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// TokenDetails ...
type TokenDetails struct {
	AccessToken  string
	RefreshToken string
	AccessUUID   string
	RefreshUUID  string
	AtExpires    int64
	RtExpires    int64
}

// AccessDetails ...
type AccessDetails struct {
	AccessUUID string
	UserID     int64
}

// Token ...
type Token struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// TokenManager creates and parses JWTs.
type TokenManager struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
	now           func() time.Time
}

// NewTokenManager creates a token manager.
func NewTokenManager(accessSecret, refreshSecret string, accessTTL, refreshTTL time.Duration) *TokenManager {
	return &TokenManager{
		accessSecret:  []byte(accessSecret),
		refreshSecret: []byte(refreshSecret),
		accessTTL:     accessTTL,
		refreshTTL:    refreshTTL,
		now:           time.Now,
	}
}

// CreateToken ...
func (m *TokenManager) CreateToken(userID int64) (*TokenDetails, error) {
	now := m.now()
	td := &TokenDetails{
		AtExpires:   now.Add(m.accessTTL).Unix(),
		AccessUUID:  uuid.NewString(),
		RtExpires:   now.Add(m.refreshTTL).Unix(),
		RefreshUUID: uuid.NewString(),
	}

	atClaims := jwt.MapClaims{
		"authorized":  true,
		"access_uuid": td.AccessUUID,
		"user_id":     userID,
		"exp":         td.AtExpires,
	}

	at := jwt.NewWithClaims(jwt.SigningMethodHS256, atClaims)
	accessToken, err := at.SignedString(m.accessSecret)
	if err != nil {
		return nil, err
	}
	td.AccessToken = accessToken

	rtClaims := jwt.MapClaims{
		"refresh_uuid": td.RefreshUUID,
		"user_id":      userID,
		"exp":          td.RtExpires,
	}

	rt := jwt.NewWithClaims(jwt.SigningMethodHS256, rtClaims)
	refreshToken, err := rt.SignedString(m.refreshSecret)
	if err != nil {
		return nil, err
	}
	td.RefreshToken = refreshToken

	return td, nil
}

// ExtractToken ...
func (m *TokenManager) ExtractToken(r *http.Request) string {
	bearToken := strings.TrimSpace(r.Header.Get("Authorization"))
	if bearToken == "" {
		return ""
	}

	lowerToken := strings.ToLower(bearToken)
	switch {
	case strings.HasPrefix(lowerToken, "bearer "):
		return strings.TrimSpace(bearToken[len("Bearer "):])
	case strings.HasPrefix(lowerToken, "bearer:"):
		return strings.TrimSpace(bearToken[len("Bearer:"):])
	}

	strArr := strings.Fields(bearToken)
	if len(strArr) == 2 {
		return strings.TrimSpace(strArr[1])
	}

	return ""
}

// VerifyToken ...
func (m *TokenManager) VerifyToken(r *http.Request) (*jwt.Token, error) {
	tokenString := m.ExtractToken(r)
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.accessSecret, nil
	})
	if err != nil {
		return nil, err
	}
	return token, nil
}

// ExtractTokenMetadata ...
func (m *TokenManager) ExtractTokenMetadata(r *http.Request) (*AccessDetails, error) {
	token, err := m.VerifyToken(r)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	accessUUID, ok := claims["access_uuid"].(string)
	if !ok {
		return nil, errors.New("invalid access_uuid claim")
	}

	userID, err := parseUserID(claims)
	if err != nil {
		return nil, err
	}

	return &AccessDetails{
		AccessUUID: accessUUID,
		UserID:     userID,
	}, nil
}

// ParseRefreshToken extracts user metadata from a refresh token.
func (m *TokenManager) ParseRefreshToken(refreshToken string) (string, int64, error) {
	token, err := jwt.Parse(refreshToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.refreshSecret, nil
	})
	if err != nil {
		return "", 0, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", 0, errors.New("invalid token claims")
	}

	refreshUUID, ok := claims["refresh_uuid"].(string)
	if !ok {
		return "", 0, errors.New("invalid refresh_uuid claim")
	}

	userID, err := parseUserID(claims)
	if err != nil {
		return "", 0, err
	}

	return refreshUUID, userID, nil
}

func parseUserID(claims jwt.MapClaims) (int64, error) {
	userID, err := strconv.ParseInt(fmt.Sprintf("%.f", claims["user_id"]), 10, 64)
	if err != nil {
		return 0, err
	}

	return userID, nil
}

// AuthStore persists token metadata in Redis.
type AuthStore struct {
	redis *_redis.Client
	now   func() time.Time
}

// NewAuthStore creates an auth store.
func NewAuthStore(redis *_redis.Client) *AuthStore {
	return &AuthStore{
		redis: redis,
		now:   time.Now,
	}
}

// CreateAuth ...
func (s *AuthStore) CreateAuth(userID int64, td *TokenDetails) error {
	if s.redis == nil {
		return errors.New("redis is not initialized")
	}

	at := time.Unix(td.AtExpires, 0)
	rt := time.Unix(td.RtExpires, 0)
	now := s.now()

	if err := s.redis.Set(td.AccessUUID, strconv.Itoa(int(userID)), at.Sub(now)).Err(); err != nil {
		return err
	}
	if err := s.redis.Set(td.RefreshUUID, strconv.Itoa(int(userID)), rt.Sub(now)).Err(); err != nil {
		return err
	}

	return nil
}

// FetchAuth ...
func (s *AuthStore) FetchAuth(authD *AccessDetails) (int64, error) {
	if s.redis == nil {
		return 0, errors.New("redis is not initialized")
	}

	userIDValue, err := s.redis.Get(authD.AccessUUID).Result()
	if err != nil {
		return 0, err
	}

	userID, err := strconv.ParseInt(userIDValue, 10, 64)
	if err != nil {
		return 0, err
	}

	return userID, nil
}

// DeleteAuth ...
func (s *AuthStore) DeleteAuth(givenUUID string) (int64, error) {
	if s.redis == nil {
		return 0, errors.New("redis is not initialized")
	}

	deleted, err := s.redis.Del(givenUUID).Result()
	if err != nil {
		return 0, err
	}

	return deleted, nil
}
