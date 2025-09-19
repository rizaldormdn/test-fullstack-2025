// Package auth provides authentication and authorization services
package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

// User represents the user data structure in Redis
type User struct {
	RealName string `json:"realname" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// RegisterRequest represents the register request payload
type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=3"`
	RealName string `json:"realname" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// Claims represents JWT claims
type Claims struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

// Service handles authentication logic
type Service struct {
	redisClient *redis.Client
	jwtSecret   []byte
}

// NewService creates a new authentication service instance
func NewService(redisClient *redis.Client, jwtSecret string) *Service {
	return &Service{
		redisClient: redisClient,
		jwtSecret:   []byte(jwtSecret),
	}
}

// HashPassword hashes a password using bcrypt
func (s *Service) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash compares password with hash
func (s *Service) CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateJWT generates a JWT token for authenticated user
func (s *Service) GenerateJWT(username, email string) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)
	
	claims := &Claims{
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "fiber-redis-auth",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

// ValidateJWT validates and parses JWT token
func (s *Service) ValidateJWT(tokenString string) (*Claims, error) {
	claims := &Claims{}
	
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})
	
	if err != nil {
		return nil, err
	}
	
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	
	return claims, nil
}

// GetUser retrieves user from Redis
func (s *Service) GetUser(ctx context.Context, username string) (*User, error) {
	key := fmt.Sprintf("login_%s", username)
	
	val, err := s.redisClient.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("redis error: %w", err)
	}
	
	var user User
	if err := json.Unmarshal([]byte(val), &user); err != nil {
		return nil, fmt.Errorf("failed to parse user data: %w", err)
	}
	
	return &user, nil
}

// SaveUser saves user to Redis
func (s *Service) SaveUser(ctx context.Context, username string, user *User) error {
	key := fmt.Sprintf("login_%s", username)
	
	userData, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user data: %w", err)
	}
	
	err = s.redisClient.Set(ctx, key, userData, 0).Err()
	if err != nil {
		return fmt.Errorf("failed to save user to redis: %w", err)
	}
	
	return nil
}

// RegisterUser handles user registration
func (s *Service) RegisterUser(ctx context.Context, req *RegisterRequest) error {
	// Check if user already exists
	if _, err := s.GetUser(ctx, req.Username); err == nil {
		return fmt.Errorf("username already exists")
	}
	
	// Hash password
	hashedPassword, err := s.HashPassword(req.Password)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	
	// Create user
	user := &User{
		RealName: req.RealName,
		Email:    req.Email,
		Password: hashedPassword,
	}
	
	// Save to Redis
	return s.SaveUser(ctx, req.Username, user)
}

// AuthenticateUser handles user authentication
func (s *Service) AuthenticateUser(ctx context.Context, req *LoginRequest) (*User, string, error) {
	// Get user from Redis
	user, err := s.GetUser(ctx, req.Username)
	if err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}
	
	// Verify password
	if !s.CheckPasswordHash(req.Password, user.Password) {
		return nil, "", fmt.Errorf("invalid credentials")
	}
	
	// Generate JWT token
	token, err := s.GenerateJWT(req.Username, user.Email)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}
	
	// Don't return password in response
	userResponse := &User{
		RealName: user.RealName,
		Email:    user.Email,
		Password: "", // Remove password from response
	}
	
	return userResponse, token, nil
}

// SeedTestData adds sample users for testing
func (s *Service) SeedTestData(ctx context.Context) error {
	// Check if test user already exists
	if _, err := s.GetUser(ctx, "testuser"); err == nil {
		return nil // Test data already exists
	}
	
	testUser := &RegisterRequest{
		Username: "testuser",
		RealName: "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	
	return s.RegisterUser(ctx, testUser)
}