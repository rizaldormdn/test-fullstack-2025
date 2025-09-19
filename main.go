package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/redis/go-redis/v9"

	"test-fullstack-2025/auth"     
	"test-fullstack-2025/factorial" 
)

// AppMode represents the application mode
type AppMode string

const (
	ModeFactorial AppMode = "factorial"
	ModeLogin     AppMode = "login"
	ModeBoth      AppMode = "both"
)

// initRedis initializes Redis connection
func initRedis() *redis.Client {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "localhost:6379"
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisURL,
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	// Test connection
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Println("✅ Connected to Redis successfully")
	return rdb
}

// generateRandomSecret generates a random JWT secret
func generateRandomSecret() string {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		log.Fatal("Failed to generate random secret")
	}
	return hex.EncodeToString(bytes)
}

// seedTestData adds sample users for testing
func seedTestData(authService *auth.Service) {
	ctx := context.Background()

	if err := authService.SeedTestData(ctx); err != nil {
		log.Printf("Failed to seed test data: %v", err)
		return
	}

	log.Println("✅ Test data seeded successfully")
	log.Println("Test credentials: username=testuser, password=password123")
}

// runFactorialDemo runs the factorial calculator demo
func runFactorialDemo() {
	fmt.Println("🚀 Factorial Division Calculator")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("Formula: f(n) = ceil(n! / 2^n)")

	// Interactive examples
	fmt.Println("\n=== Examples ===")

	testValues := []int{0, 1, 2, 3, 4, 5, 6, 10}

	fmt.Println("Results:")
	for _, n := range testValues {
		result, err := factorial.Divide(n)
		if err != nil {
			fmt.Printf("f(%2d): Error - %v\n", n, err)
		} else {
			fmt.Printf("f(%2d) = %d\n", n, result)
		}
	}

	// Test error handling
	fmt.Println("\n=== Error Handling ===")
	errorCases := []int{-1, -5}

	for _, n := range errorCases {
		result, err := factorial.Divide(n)
		if err != nil {
			fmt.Printf("f(%2d): ✅ Error handled correctly - %v\n", n, err)
		} else {
			fmt.Printf("f(%2d): ❌ Expected error but got result %d\n", n, result)
		}
	}

	fmt.Println("\n✨ Factorial Division Calculator completed successfully!")
}

// setupFactorialRoutes adds factorial endpoints to the app
func setupFactorialRoutes(app *fiber.App) {
	factorialAPI := app.Group("/api/v1/factorial")

	// Calculate factorial division
	factorialAPI.Get("/calculate/:n", func(c *fiber.Ctx) error {
		n, err := c.ParamsInt("n")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": "Invalid number parameter",
			})
		}

		result, err := factorial.Divide(n)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"input":   n,
				"result":  result,
				"formula": "ceil(n! / 2^n)",
			},
		})
	})

	// Run basic tests
	factorialAPI.Get("/test", func(c *fiber.Ctx) error {
		testCases := []struct {
			input    int
			expected int64
			hasError bool
		}{
			{0, 1, false},
			{1, 1, false},
			{2, 1, false},
			{3, 1, false},
			{4, 2, false},
			{5, 4, false},
			{-1, 0, true},
		}

		results := make([]map[string]interface{}, 0)
		passed := 0
		total := len(testCases)

		for _, tc := range testCases {
			result, err := factorial.Divide(tc.input)
			testResult := map[string]interface{}{
				"input":    tc.input,
				"expected": tc.expected,
				"result":   result,
				"hasError": tc.hasError,
				"passed":   false,
			}

			if tc.hasError {
				if err != nil {
					testResult["passed"] = true
					passed++
				}
			} else {
				if err == nil && result == tc.expected {
					testResult["passed"] = true
					passed++
				}
			}

			if err != nil {
				testResult["error"] = err.Error()
			}

			results = append(results, testResult)
		}

		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"tests":       results,
				"passed":      passed,
				"total":       total,
				"successRate": float64(passed) / float64(total) * 100,
			},
		})
	})
}

// setupAuthRoutes configures authentication routes
func setupAuthRoutes(app *fiber.App, authService *auth.Service, handlers *auth.Handlers) {
	api := app.Group("/api/v1/auth")

	// Public routes
	api.Post("/register", handlers.Register)
	api.Post("/login", handlers.Login)

	// Protected routes
	protected := api.Group("/", auth.AuthMiddleware(authService))
	protected.Get("/profile", handlers.Profile)
	protected.Get("/users/:username", handlers.GetUser)
}

// setupCommonRoutes configures common routes
func setupCommonRoutes(app *fiber.App) {
	// Health check
	app.Get("/api/v1/health", func(c *fiber.Ctx) error {
		return c.JSON(auth.APIResponse{
			Success: true,
			Message: "Service is healthy",
			Data: map[string]interface{}{
				"timestamp": time.Now().Unix(),
				"version":   "1.0.0",
				"services":  []string{"factorial", "auth"},
			},
		})
	})

	// Root route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "🚀 Unified API - Factorial Calculator & Auth System",
			"version": "1.0.0",
			"services": fiber.Map{
				"factorial": fiber.Map{
					"calculate": "GET /api/v1/factorial/calculate/:n",
					"test":      "GET /api/v1/factorial/test",
				},
				"auth": fiber.Map{
					"register": "POST /api/v1/auth/register",
					"login":    "POST /api/v1/auth/login",
					"profile":  "GET /api/v1/auth/profile (protected)",
					"users":    "GET /api/v1/auth/users/:username (protected)",
				},
				"common": fiber.Map{
					"health": "GET /api/v1/health",
					"root":   "GET /",
				},
			},
		})
	})
}

// runWebServer starts the Fiber web server with both services
func runWebServer() {
	log.Println("🚀 Starting Unified Web Server (Factorial + Auth)")

	// Initialize Redis
	redisClient := initRedis()
	defer redisClient.Close()

	// JWT Secret
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = generateRandomSecret()
		log.Printf("⚠️ Using generated JWT secret: %s", jwtSecret)
		log.Println("💡 Set JWT_SECRET environment variable for production")
	}

	// Initialize services
	authService := auth.NewService(redisClient, jwtSecret)
	handlers := auth.NewHandlers(authService)

	// Seed test data
	seedTestData(authService)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Unified API - Factorial & Auth",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}

			return c.Status(code).JSON(auth.APIResponse{
				Success: false,
				Message: err.Error(),
			})
		},
	})

	// Middleware
	app.Use(logger.New(logger.Config{
		Format: "${pid} ${locals:requestid} ${status} - ${method} ${path}\n",
	}))
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// Setup routes
	setupCommonRoutes(app)
	setupFactorialRoutes(app)
	setupAuthRoutes(app, authService, handlers)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("🚀 Server starting on port %s", port)
	log.Printf("📚 Available Services:")
	log.Printf("  🧮 Factorial Calculator:")
	log.Printf("    GET  /api/v1/factorial/calculate/:n - Calculate factorial division")
	log.Printf("    GET  /api/v1/factorial/test - Run test suite")
	log.Printf("  🔐 Authentication:")
	log.Printf("    POST /api/v1/auth/register - Register new user")
	log.Printf("    POST /api/v1/auth/login - User login")
	log.Printf("    GET  /api/v1/auth/profile - Get user profile (protected)")
	log.Printf("    GET  /api/v1/auth/users/:username - Get user by username (protected)")
	log.Printf("  🔧 Common:")
	log.Printf("    GET  /api/v1/health - Health check")
	log.Printf("    GET  / - API documentation")

	log.Fatal(app.Listen(":" + port))
}

// getMode determines the application mode from command line arguments or environment
func getMode() AppMode {
	// Check command line arguments
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "factorial":
			return ModeFactorial
		case "login", "auth":
			return ModeLogin
		case "server", "web", "both":
			return ModeBoth
		}
	}

	// Check environment variable
	mode := os.Getenv("APP_MODE")
	switch mode {
	case "factorial":
		return ModeFactorial
	case "login", "auth":
		return ModeLogin
	case "server", "web", "both":
		return ModeBoth
	default:
		return ModeBoth // Default to both
	}
}

// printUsage prints usage information
func printUsage() {
	fmt.Println("🚀 Unified Application - Factorial Calculator & Auth System")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("Usage:")
	fmt.Println("  go run main.go [mode]")
	fmt.Println()
	fmt.Println("Modes:")
	fmt.Println("  factorial  - Run factorial calculator demo only")
	fmt.Println("  login/auth - Run authentication web server only")
	fmt.Println("  server/web/both - Run unified web server (default)")
	fmt.Println()
	fmt.Println("Environment Variables:")
	fmt.Println("  APP_MODE      - Application mode (factorial|login|both)")
	fmt.Println("  REDIS_URL     - Redis connection URL (default: localhost:6379)")
	fmt.Println("  REDIS_PASSWORD - Redis password")
	fmt.Println("  JWT_SECRET    - JWT secret key")
	fmt.Println("  PORT          - Server port (default: 3000)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  go run main.go factorial")
	fmt.Println("  go run main.go server")
	fmt.Println("  APP_MODE=factorial go run main.go")
	fmt.Println("  PORT=8080 go run main.go")
}

func main() {
	// Show help if requested
	if len(os.Args) > 1 && (os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help") {
		printUsage()
		return
	}

	mode := getMode()

	log.Printf("🚀 Starting application in %s mode", mode)

	switch mode {
	case ModeFactorial:
		log.Println("Running Factorial Calculator Demo")
		runFactorialDemo()

	case ModeLogin:
		log.Println("Running Authentication Web Server")
		runWebServer()

	case ModeBoth:
		log.Println("Running Unified Web Server")
		runWebServer()

	default:
		log.Printf("Unknown mode: %s", mode)
		printUsage()
	}
}
