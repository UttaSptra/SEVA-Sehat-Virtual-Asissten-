package seeders

import (
	"seva-backend/models"
	"seva-backend/config"
)

func Seed() {
	db := config.DB

	db.FirstOrCreate(&models.HealthParameter{}, models.HealthParameter{
		Name:     "sleep_hours",
		Label:    "Sleep Hours",
		DataType: "number",
		MinValue: 0,
		MaxValue: 24,
		Required: true,
	})

	db.FirstOrCreate(&models.HealthParameter{}, models.HealthParameter{
		Name:     "stress_level",
		Label:    "Stress Level",
		DataType: "number",
		MinValue: 1,
		MaxValue: 10,
		Required: true,
	})

	db.FirstOrCreate(&models.HealthParameter{}, models.HealthParameter{
		Name:     "steps",
		Label:    "Steps Count",
		DataType: "number",
		MinValue: 0,
		MaxValue: 30000,
		Required: false,
	})

	db.FirstOrCreate(&models.AnalysisRule{}, models.AnalysisRule{
		Name:        "Low Sleep Rule",
		Description: "Increase risk if sleep < 6 hours",
		Condition:   `{"parameter":"sleep_hours","operator":"<","value":6}`,
		Effect:      `{"risk_add":20}`,
	})

	db.FirstOrCreate(&models.AnalysisRule{}, models.AnalysisRule{
		Name:        "High Stress Rule",
		Description: "Increase risk if stress > 7",
		Condition:   `{"parameter":"stress_level","operator":">","value":7}`,
		Effect:      `{"risk_add":15}`,
	})

	db.FirstOrCreate(&models.RecommendationTemplate{}, models.RecommendationTemplate{
		Category: "sleep",
		Level:    "high",
		Template: "Your sleep is critically low. Try to sleep earlier and avoid caffeine at night.",
	})

	db.FirstOrCreate(&models.RecommendationTemplate{}, models.RecommendationTemplate{
		Category: "stress",
		Level:    "medium",
		Template: "Your stress level is above normal. Try breathing exercises or short breaks.",
	})
}
