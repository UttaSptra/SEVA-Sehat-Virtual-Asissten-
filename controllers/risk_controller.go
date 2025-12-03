package controllers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"seva-backend/config"
	"seva-backend/models"
)

// @Summary Calculate risk from latest health log (manual trigger)
// @Tags Risk
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} models.Risk
// @Router /risk/calculate [post]
func RiskCalculate(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var health models.HealthLog
	if err := config.DB.
		Where("user_id = ?", userID).
		Order("created_at desc").
		First(&health).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no health log"})
	}

	score := 0.0
	factors := ""

	if health.SleepHours > 0 && health.SleepHours < 7 {
		score += 25
		factors += "- Jam tidur kurang dari 7 jam\n"
	}

	if health.StressLevel >= 7 {
		score += 35
		factors += "- Tingkat stres tinggi\n"
	}

	if health.Steps > 0 && health.Steps < 5000 {
		score += 20
		factors += "- Aktivitas fisik harian rendah (langkah sedikit)\n"
	}

	if score > 100 {
		score = 100
	}

	level := "low"
	if score >= 70 {
		level = "high"
	} else if score >= 40 {
		level = "medium"
	}

	risk := models.Risk{
		UserID:    userID,
		Score:     score,
		Level:     level,
		Factors:   factors,
		CreatedAt: time.Now(),
	}

	if err := config.DB.Create(&risk).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to save risk"})
	}

	return c.JSON(risk)
}

// @Summary Get today's risk
// @Tags Risk
// @Security BearerAuth
// @Produce json
// @Success 200 {object} models.Risk
// @Router /risk/today [get]
func RiskToday(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var risk models.Risk
	if err := config.DB.
		Where("user_id = ? AND created_at::date = CURRENT_DATE", userID).
		Order("created_at desc").
		First(&risk).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no risk for today"})
	}

	return c.JSON(risk)
}

// @Summary Get risk history
// @Tags Risk
// @Security BearerAuth
// @Produce json
// @Success 200 {array} models.Risk
// @Router /risk/history [get]
func RiskHistory(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var risks []models.Risk
	if err := config.DB.
		Where("user_id = ?", userID).
		Order("created_at desc").
		Find(&risks).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to load risk history"})
	}

	return c.JSON(risks)
}