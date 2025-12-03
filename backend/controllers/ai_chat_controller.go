package controllers

import (
	"context"
    "fmt"
    "os"
    "time"
	"strings"

    "github.com/gofiber/fiber/v2"
    "github.com/sashabaranov/go-openai"

    "seva-backend/config"
    "seva-backend/models"
    "seva-backend/utils"
)

var aiClient *openai.Client

type ChatRequest struct {
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

type AnalyzeResponse struct {
	Analysis struct {
		ID         uint      `json:"id"`
		UserID     uint      `json:"user_id"`
		RiskScore  float64   `json:"risk_score"`
		RiskLevel  string    `json:"risk_level"`
		Factors    string    `json:"factors"`
		Summary    string    `json:"summary"`
		Details    string    `json:"details"`
		DailyPlan  []string  `json:"daily_plan"`
		CreatedAt  time.Time `json:"created_at"`
	} `json:"analysis"`
	Risk models.Risk `json:"risk"`
}

type ChatHistoryResponse struct {
	Messages []struct {
		Role      string    `json:"role"`
		Message   string    `json:"message"`
		CreatedAt time.Time `json:"created_at"`
	} `json:"messages"`
}

func init() {
    apiKey := os.Getenv("DEEPSEEK_API_KEY")
    if apiKey == "" {
        panic("DEEPSEEK_API_KEY is not set in environment")
    }

    cfg := openai.DefaultConfig(apiKey)

    cfg.BaseURL = "https://api.deepseek.com/v1"

    aiClient = openai.NewClientWithConfig(cfg)
}

// AIAnalyze godoc
// @Summary      Trigger analysis for latest health log
// @Description  Analisis health log terbaru, hitung risiko, dan hasilkan rencana preventif harian
// @Tags         AI
// @Accept       json
// @Produce      json
// @Success      200  {object}  AnalyzeResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Security     BearerAuth
// @Router       /ai/analyze [post]
func AIAnalyze(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var health models.HealthLog
	if err := config.DB.
		Where("user_id = ?", userID).
		Order("created_at desc").
		First(&health).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no health log"})
	}

	var params []models.HealthParameter
	if err := config.DB.Find(&params).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "cannot load parameters"})
	}

	healthContext := utils.BuildHealthContext(health, params)

	query := utils.BuildRetrievalQuery(healthContext)
	chunks, err := utils.RetrieveKnowledgeChunks(userID, query, 15)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to retrieve knowledge"})
	}
	knowledgeContext := utils.BuildKnowledgeContext(chunks, 1200) 

	systemPrompt := `
	You are SEVA, a preventive health analysis agent.

	Rules:
	- Analyze ONLY based on the provided health data and knowledge context.
	- Use the Knowledge Context as scientific / reference background.
	- DO NOT make up medical facts outside the context.
	- DO NOT diagnose diseases.
	- Respond ONLY in JSON.
	`

		userPrompt := fmt.Sprintf(`
	User Health Data:
	%s

	Knowledge Context (from trusted sources such as Kemenkes or journals):
	%s

	Return JSON ONLY in this format:
	{
	"risk_score": number,
	"risk_level": "low" | "medium" | "high",
	"factors": ["..."],
	"summary": "ringkasan analisis dalam Bahasa Indonesia",
	"recommendations": ["saran 1", "saran 2", "saran 3"]
	}
	`, healthContext, knowledgeContext)

	resp, err := aiClient.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "deepseek-chat",
			Messages: []openai.ChatCompletionMessage{
				{Role: "system", Content: systemPrompt},
				{Role: "user", Content: userPrompt},
			},
			MaxTokens: 600,
		},
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	raw := resp.Choices[0].Message.Content

	payload, err := utils.ParseAIAnalysis(raw)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   "failed to parse AI JSON",
			"raw_ai":  raw,
			"details": err.Error(),
		})
	}

	factorsText := ""
	if len(payload.Factors) > 0 {
		factorsText = "- " + strings.Join(payload.Factors, "\n- ")
	}

	risk := models.Risk{
		UserID:    userID,
		Score:     payload.RiskScore,
		Level:     payload.RiskLevel,
		Factors:   factorsText,
		CreatedAt: time.Now(),
	}
	if err := config.DB.Create(&risk).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to save risk"})
	}

	dailyPlan := buildDailyPlan(payload.RiskLevel, health)

	analysis := models.AnalysisResult{
		UserID:    userID,
		RiskScore: payload.RiskScore,
		RiskLevel: payload.RiskLevel,
		Factors:   factorsText,
		Summary:   payload.Summary,
		Details:   utils.CleanJSONText(raw),
		CreatedAt: time.Now(),
		DailyPlan: strings.Join(dailyPlan, "\n"),
	}
	if err := config.DB.Create(&analysis).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to save analysis"})
	}

	return c.JSON(fiber.Map{
		"analysis": fiber.Map{
			"id":          analysis.ID,
			"user_id":     analysis.UserID,
			"risk_score":  analysis.RiskScore,
			"risk_level":  analysis.RiskLevel,
			"factors":     analysis.Factors,
			"summary":     analysis.Summary,
			"details":     analysis.Details,
			"daily_plan":  dailyPlan, 
			"created_at":  analysis.CreatedAt,
		},
		"risk": risk, 
	})
}

// AIChat godoc
// @Summary Chat with SEVA AI Assistant
// @Tags AI
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ChatRequest true "Chat message"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /ai/chat [post]
func AIChat(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var req ChatRequest
	if err := c.BodyParser(&req); err != nil || req.Message == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}

	config.DB.Create(&models.ChatMessage{
		UserID:  userID,
		Role:    "user",
		Message: req.Message,
	})

	var health models.HealthLog
	config.DB.Where("user_id = ?", userID).
		Order("created_at DESC").
		First(&health)

	var analysis models.AnalysisResult
	config.DB.Where("user_id = ?", userID).
		Order("created_at DESC").
		First(&analysis)

	systemPrompt := fmt.Sprintf(`
	You are SEVA, a friendly preventive health assistant.
	Use the user's latest health analysis and respond empathetically.

	User profile:
	Sleep: %.1f
	Stress: %.1f
	Steps: %.1f
	Risk Level: %s

	Rules:
	- Jangan diagnosa penyakit
	- Jawab singkat, jelas, ramah
	`, health.SleepHours, health.StressLevel, health.Steps, analysis.RiskLevel)

	resp, err := aiClient.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "deepseek-chat",
			Messages: []openai.ChatCompletionMessage{
				{Role: "system", Content: systemPrompt},
				{Role: "user", Content: req.Message},
			},
			MaxTokens: 200,
		},
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	replyText := strings.TrimSpace(resp.Choices[0].Message.Content)

	config.DB.Create(&models.ChatMessage{
		UserID:  userID,
		Role:    "assistant",
		Message: replyText,
	})

	return c.JSON(fiber.Map{"reply": replyText})
}

func AITodayAnalysis(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var analysis models.AnalysisResult
	if err := config.DB.
		Where("user_id = ? AND created_at::date = CURRENT_DATE", userID).
		Order("created_at desc").
		First(&analysis).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no analysis for today"})
	}

	return c.JSON(analysis)
}

func AIRecommendation(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var analysis models.AnalysisResult
	if err := config.DB.
		Where("user_id = ?", userID).
		Order("created_at desc").
		First(&analysis).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "no analysis yet"})
	}

	var tmpl models.RecommendationTemplate
	err := config.DB.
		Where("level = ?", analysis.RiskLevel).
		First(&tmpl).Error

	resp := fiber.Map{
		"risk_score": analysis.RiskScore,
		"risk_level": analysis.RiskLevel,
		"factors":    analysis.Factors,
		"summary":    analysis.Summary,
	}

	if err == nil {
		resp["template"] = tmpl.Template
		resp["category"] = tmpl.Category
	}

	return c.JSON(resp)
}

// AIChatHistory godoc
// @Summary      Get chat history
// @Description  Ambil riwayat chat terbaru antara user dan SEVA
// @Tags         AI
// @Accept       json
// @Produce      json
// @Success      200  {object}  ChatHistoryResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Security     BearerAuth
// @Router       /ai/chat/history [get]
func AIChatHistory(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var msgs []models.ChatMessage
	if err := config.DB.
		Where("user_id = ?", userID).
		Order("created_at ASC").
		Limit(50).
		Find(&msgs).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load history",
		})
	}

	type Msg struct {
		Role      string    `json:"role"`
		Message   string    `json:"message"`
		CreatedAt time.Time `json:"created_at"`
	}

	resp := make([]Msg, 0, len(msgs))
	for _, m := range msgs {
		resp = append(resp, Msg{
			Role:      m.Role,
			Message:   m.Message,
			CreatedAt: m.CreatedAt,
		})
	}

	return c.JSON(fiber.Map{
		"messages": resp,
	})
}

func buildDailyPlan(riskLevel string, log models.HealthLog) []string {
	plan := []string{
		"Minum air putih setidaknya 6–8 gelas per hari",
		"Sediakan waktu 5–10 menit untuk latihan pernapasan atau relaksasi",
	}

	// Contoh rule sederhana, silakan modif:
	if log.SleepHours < 7 {
		plan = append(plan, "Usahakan tidur minimal 7 jam malam ini dengan jam tidur yang konsisten.")
	}
	if log.Steps < 8000 {
		plan = append(plan, "Tambah aktivitas fisik seperti jalan kaki santai sampai minimal 8.000 langkah.")
	}
	if log.StressLevel >= 7 {
		plan = append(plan, "Luangkan 10–15 menit untuk aktivitas yang menenangkan (journaling, stretching, ibadah, atau hobi ringan).")
	}

	switch riskLevel {
	case "high":
		plan = append(plan,
			"Jika keluhan berlanjut atau memburuk, pertimbangkan konsultasi ke tenaga kesehatan dalam 1–3 hari.",
		)
	case "medium":
		plan = append(plan,
			"Pantau kondisi selama beberapa hari, bila tidak membaik segera konsultasi ke tenaga kesehatan.",
		)
	default:
		// low
		plan = append(plan,
			"Pertahankan kebiasaan sehat dan lanjutkan pencatatan health log setiap hari.",
		)
	}

	return plan
}
