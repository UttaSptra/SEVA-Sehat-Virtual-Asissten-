package controllers

import (
	"time"
	"seva-backend/config"
	"seva-backend/models"
	"seva-backend/services"
	"gorm.io/datatypes"
	"encoding/json"


	"github.com/gofiber/fiber/v2"
)

func calculateHealthScore(steps int, sleep float32, heart int) int {
	score := 0

	if steps >= 7000 {
		score += 40
	} else {
		score += 20
	}

	if sleep >= 7 {
		score += 40
	} else {
		score += 20
	}

	if heart >= 60 && heart <= 100 {
		score += 20
	} else {
		score += 5
	}

	return score
}

// @Summary Submit health log
// @Tags Health
// @Accept json
// @Produce json
// @Param request body models.HealthLogRequest true "Health Data"
// @Security BearerAuth
// @Success 200 {object} map[string]any
// @Router /health [post]
func CreateHealthLog(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var req models.HealthLogRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	score := calculateHealthScore(req.Steps, req.SleepHours, req.HeartRate)

	var jsonData datatypes.JSON
	if req.Data != nil {
		bytes, _ := json.Marshal(req.Data)
		jsonData = datatypes.JSON(bytes)
	}

	health := models.HealthLog{
		UserID:        userID,
		Steps:         float64(req.Steps),
		SleepHours:    float64(req.SleepHours),
		HeartRate:     float64(req.HeartRate),
		StressLevel:   float64(req.StressLevel),
		BloodPressure: req.BloodPressure,
		Data:          jsonData,
		HealthScore:   score,
		CreatedAt:     time.Now(),
	}

	if err := config.DB.Create(&health).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to save health log"})
	}

	var user models.User
	config.DB.First(&user, userID)

	riskScore, level, factors := services.CalculateRiskFromLog(health, &user)

	risk := models.Risk{
		UserID:    userID,
		Score:     float64(riskScore),
		Level:     level,
		Factors:   factors,
		CreatedAt: time.Now(),
	}

	config.DB.Create(&risk)

	return c.JSON(fiber.Map{
		"message":       "Health log created",
		"health_score":  health.HealthScore,
		"risk_score":    risk.Score,
		"risk_level":    risk.Level,
		"risk_factors":  risk.Factors,
		"log_id":        health.ID,
	})
}

// @Summary Get today health log
// @Tags Health
// @Security BearerAuth
// @Success 200 {object} models.HealthLog
// @Router /health/today [get]
func GetToday(c *fiber.Ctx) error {
	user := c.Locals("userID").(uint)

	var log models.HealthLog

	config.DB.Where("user_id = ? AND DATE(created_at) = CURRENT_DATE", user).Last(&log)

	return c.JSON(log)
}

// @Summary Health history
// @Tags Health
// @Security BearerAuth
// @Success 200 {array} models.HealthLog
// @Router /health/history [get]
func GetHistory(c *fiber.Ctx) error {
	user := c.Locals("userID").(uint)

	var logs []models.HealthLog
	config.DB.Where("user_id = ?", user).Order("created_at desc").Find(&logs)

	return c.JSON(logs)
}

