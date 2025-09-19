package auth

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

// APIResponse represents standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// LoginResponse represents the login response
type LoginResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Token   string `json:"token,omitempty"`
	User    *User  `json:"user,omitempty"`
}

// Handlers contains all HTTP handlers for authentication
type Handlers struct {
	authService *Service
}

// NewHandlers creates a new handlers instance
func NewHandlers(authService *Service) *Handlers {
	return &Handlers{
		authService: authService,
	}
}

// Register handles user registration
func (h *Handlers) Register(c *fiber.Ctx) error {
	// Log incoming request
	fmt.Printf("🔍 Register request received\n")
	fmt.Printf("📋 Headers: %v\n", c.GetReqHeaders())
	fmt.Printf("📝 Body: %s\n", string(c.Body()))

	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		fmt.Printf("❌ Body parsing error: %v\n", err)
		return c.Status(400).JSON(APIResponse{
			Success: false,
			Message: fmt.Sprintf("Invalid request format: %v", err),
		})
	}

	fmt.Printf("✅ Parsed request: %+v\n", req)

	// Basic validation
	if req.Username == "" || req.Password == "" || req.Email == "" || req.RealName == "" {
		fmt.Printf("❌ Validation failed: missing fields\n")
		fmt.Printf("  Username: '%s' (empty: %v)\n", req.Username, req.Username == "")
		fmt.Printf("  RealName: '%s' (empty: %v)\n", req.RealName, req.RealName == "")
		fmt.Printf("  Email: '%s' (empty: %v)\n", req.Email, req.Email == "")
		fmt.Printf("  Password: '%s' (empty: %v)\n", req.Password, req.Password == "")

		return c.Status(400).JSON(APIResponse{
			Success: false,
			Message: "All fields are required",
		})
	}

	if len(req.Password) < 6 {
		fmt.Printf("❌ Password too short: %d characters (minimum 6)\n", len(req.Password))
		return c.Status(400).JSON(APIResponse{
			Success: false,
			Message: "Password must be at least 6 characters",
		})
	}

	fmt.Printf("✅ Validation passed, attempting to register user\n")

	ctx := context.Background()
	if err := h.authService.RegisterUser(ctx, &req); err != nil {
		fmt.Printf("❌ Registration failed: %v\n", err)
		return c.Status(400).JSON(APIResponse{
			Success: false,
			Message: err.Error(),
		})
	}

	fmt.Printf("🎉 User registered successfully: %s\n", req.Username)
	return c.Status(201).JSON(APIResponse{
		Success: true,
		Message: "User registered successfully",
	})
}

// Login handles user authentication
func (h *Handlers) Login(c *fiber.Ctx) error {
	// Log incoming request
	fmt.Printf("🔍 Login request received\n")
	fmt.Printf("📝 Body: %s\n", string(c.Body()))

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		fmt.Printf("❌ Body parsing error: %v\n", err)
		return c.Status(400).JSON(APIResponse{
			Success: false,
			Message: fmt.Sprintf("Invalid request format: %v", err),
		})
	}

	fmt.Printf("✅ Parsed login request: username='%s', password='%s'\n", req.Username, req.Password)

	if req.Username == "" || req.Password == "" {
		fmt.Printf("❌ Login validation failed: missing credentials\n")
		return c.Status(400).JSON(APIResponse{
			Success: false,
			Message: "Username and password are required",
		})
	}

	ctx := context.Background()
	user, token, err := h.authService.AuthenticateUser(ctx, &req)
	if err != nil {
		fmt.Printf("❌ Authentication failed: %v\n", err)
		return c.Status(401).JSON(APIResponse{
			Success: false,
			Message: err.Error(),
		})
	}

	fmt.Printf("🎉 Login successful for user: %s\n", req.Username)
	return c.JSON(LoginResponse{
		Success: true,
		Message: "Login successful",
		Token:   token,
		User:    user,
	})
}

// Profile handles getting user profile
func (h *Handlers) Profile(c *fiber.Ctx) error {
	username := c.Locals("username").(string)

	ctx := context.Background()
	user, err := h.authService.GetUser(ctx, username)
	if err != nil {
		return c.Status(404).JSON(APIResponse{
			Success: false,
			Message: "User not found",
		})
	}

	// Remove password from response
	user.Password = ""

	return c.JSON(APIResponse{
		Success: true,
		Message: "Profile retrieved successfully",
		Data:    user,
	})
}

// GetUser handles getting user by username
func (h *Handlers) GetUser(c *fiber.Ctx) error {
	username := c.Params("username")

	ctx := context.Background()
	user, err := h.authService.GetUser(ctx, username)
	if err != nil {
		return c.Status(404).JSON(APIResponse{
			Success: false,
			Message: "User not found",
		})
	}

	// Remove password from response
	user.Password = ""

	return c.JSON(APIResponse{
		Success: true,
		Message: "User retrieved successfully",
		Data:    user,
	})
}
