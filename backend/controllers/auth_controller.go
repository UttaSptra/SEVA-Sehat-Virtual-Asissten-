package controllers

import (
    "time"

    "github.com/gofiber/fiber/v2"
    "github.com/golang-jwt/jwt/v4"
    "golang.org/x/crypto/bcrypt"

    "seva-backend/config"
    "seva-backend/models"
)

var JWT_SECRET = []byte("supersecretkey123")

// Register godoc
// @Summary Register new user
// @Description Create a new user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.RegisterRequest true "Register Request"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /register [post]
func Register(c *fiber.Ctx) error {
    var req models.RegisterRequest

    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
    }

    hashed, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 14)

    user := models.User{
        Name: req.Name,
        Email: req.Email,
        Password: string(hashed),
    }

    if err := config.DB.Create(&user).Error; err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "email already used"})
    }

    return c.JSON(fiber.Map{"message": "register success"})
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "Login Request"
// @Success 200 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /login [post]
func Login(c *fiber.Ctx) error {
    var req models.LoginRequest

    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
    }

    var user models.User
    config.DB.Where("email = ?", req.Email).First(&user)

    if user.ID == 0 {
        return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
    }

    if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
        return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":  user.ID,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	signedToken, _ := token.SignedString(JWT_SECRET)

	return c.JSON(fiber.Map{"token": signedToken})
}