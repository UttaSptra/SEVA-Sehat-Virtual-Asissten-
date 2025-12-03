package main

import (
	"os"
	

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
    fiberSwagger "github.com/swaggo/fiber-swagger"
    _ "seva-backend/docs"

    "seva-backend/controllers"
    "seva-backend/middleware"
    "seva-backend/config"
	"seva-backend/models"
	"seva-backend/seeders"
	
)

// @title SEVA API Documentation
// @version 1.0
// @description API for SEVA Health Assistant
// @host localhost:5000
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
    // Load env
    os.Setenv("DB_HOST", "localhost")
    os.Setenv("DB_USER", "postgres")
    os.Setenv("DB_PASSWORD", "123")
    os.Setenv("DB_NAME", "seva_db")
    os.Setenv("DB_PORT", "5432")

    // Connect DB
    config.ConnectDB()

    // Auto migration
    config.DB.AutoMigrate(
        &models.User{},
        &models.HealthLog{},
        &models.Risk{},
        &models.HealthParameter{},
        &models.AnalysisRule{},
        &models.RecommendationTemplate{},
        &models.AnalysisResult{},
		&models.KnowledgeSource{},
		&models.KnowledgeChunk{},
		&models.ChatMessage{},
    )
	
	seeders.Seed()

    app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
	}))

    app.Get("/", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{
            "message": "Backend SEVA Running",
        })
    })

	// AUTH LOG 
	app.Post("/register", controllers.Register)
	app.Post("/login", controllers.Login)
	app.Get("/me", middleware.AuthRequired, func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"user": "authenticated"})
	})

	// HEALTH LOG 
	app.Post("/health", middleware.AuthRequired, controllers.CreateHealthLog)
	app.Get("/health/today", middleware.AuthRequired, controllers.GetToday)
	app.Get("/health/history", middleware.AuthRequired, controllers.GetHistory)
	

	// RISK
	app.Post("/risk/calculate", middleware.AuthRequired, controllers.RiskCalculate)
	app.Get("/risk/today", middleware.AuthRequired, controllers.RiskToday)
	app.Get("/risk/history", middleware.AuthRequired, controllers.RiskHistory)

	// AI
	app.Post("/ai/chat", middleware.AuthRequired, controllers.AIChat)
	app.Get("/ai/chat/history", middleware.AuthRequired, controllers.AIChatHistory)
	app.Post("/ai/analyze", middleware.AuthRequired,controllers.AIAnalyze)
	app.Get("/ai/today-analysis", middleware.AuthRequired, controllers.AITodayAnalysis)
	app.Get("/ai/recommendation", middleware.AuthRequired, controllers.AIRecommendation)

	//Knowlage
	app.Post("/knowledge/import", middleware.AuthRequired, controllers.KnowledgeImport)
	app.Get("/knowledge/list", middleware.AuthRequired, controllers.KnowledgeList)

	app.Get("/swagger/*", fiberSwagger.WrapHandler)
    app.Listen(":5000")
}