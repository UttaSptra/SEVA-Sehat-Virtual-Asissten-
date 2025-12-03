package middleware

import (
	"fmt"
	
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"seva-backend/controllers"
)

func AuthRequired(c *fiber.Ctx) error {
	tokenString := c.Get("Authorization")

	if tokenString == "" {
		return c.Status(401).JSON(fiber.Map{"error": "no token"})
	}


	var parsedToken string
	_, err := fmt.Sscanf(tokenString, "Bearer %s", &parsedToken)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid format"})
	}

	token, err := jwt.Parse(parsedToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(controllers.JWT_SECRET), nil
	})

	if err != nil || !token.Valid {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}

	claims := token.Claims.(jwt.MapClaims)
	userID := uint(claims["id"].(float64))

	c.Locals("userID", userID)

	return c.Next()
}
