package auth

import (
	"github.com/gofiber/fiber/v2"
)

// AuthMiddleware validates JWT token
func AuthMiddleware(authService *Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(401).JSON(APIResponse{
				Success: false,
				Message: "Authorization header required",
			})
		}
		
		// Extract token from "Bearer <token>"
		if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
			return c.Status(401).JSON(APIResponse{
				Success: false,
				Message: "Invalid authorization format",
			})
		}
		
		tokenString := authHeader[7:]
		claims, err := authService.ValidateJWT(tokenString)
		if err != nil {
			return c.Status(401).JSON(APIResponse{
				Success: false,
				Message: "Invalid token",
			})
		}
		
		// Store user info in context
		c.Locals("username", claims.Username)
		c.Locals("email", claims.Email)
		
		return c.Next()
	}
}