package controllers

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"seva-backend/services"
	"seva-backend/models"
	"seva-backend/config"
	"encoding/json"
)

// @Summary Trigger analysis for latest health log
// @Tags AI
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} models.AnalysisResult
// @Router /ai/analyze [post]
func AnalyzeHandler(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	res, err := services.AnalyzeLatestHealthLog(userID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(res)
}

// @Summary Get today's analysis
// @Tags AI
// @Security BearerAuth
// @Produce json
// @Success 200 {object} models.AnalysisResult
// @Router /ai/today-analysis [get]
func GetTodayAnalysis(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var ar models.AnalysisResult
	if err := config.DB.Where("user_id = ? AND DATE(created_at) = CURRENT_DATE", userID).Order("created_at desc").First(&ar).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no analysis found today"})
	}
	return c.JSON(ar)
}

// @Summary Get recommendation (latest analysis -> template)
// @Tags AI
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /ai/recommendation [get]
func GetRecommendation(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var ar models.AnalysisResult
	if err := config.DB.Where("user_id = ? AND DATE(created_at) = CURRENT_DATE", userID).Order("created_at desc").First(&ar).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no analysis found today"})
	}

	tmpl, err := services.PickRecommendation(userID, ar.RiskLevel, ar.Factors)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no template found"})
	}

	out := tmpl.Template
	out = strings.ReplaceAll(out, "{{risk_score}}", fmt.Sprintf("%d", ar.RiskScore))

	var obj map[string]interface{}
	if json.Unmarshal([]byte(out), &obj) == nil {
		return c.JSON(obj)
	}

	return c.JSON(fiber.Map{
		"template": tmpl,
		"message":  out,
	})
}