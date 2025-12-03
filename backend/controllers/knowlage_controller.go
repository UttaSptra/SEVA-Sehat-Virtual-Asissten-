package controllers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"seva-backend/config"
	"seva-backend/models"
	"seva-backend/utils"
)

// KnowledgeImport godoc
// @Summary Import knowledge source (jurnal, artikel, dsb)
// @Tags Knowledge
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param title formData string true "Judul sumber"
// @Param tags formData string false "Tags (dipisah koma)"
// @Param source_type formData string true "Jenis sumber: text | url | file"
// @Param content formData string false "Isi teks (jika source_type=text)"
// @Param url formData string false "URL artikel/PDF (jika source_type=url atau file dari link)"
// @Param file formData file false "Upload PDF (jika source_type=file)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /knowledge/import [post]
func KnowledgeImport(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	title := strings.TrimSpace(c.FormValue("title"))
	if title == "" {
		return c.Status(400).JSON(fiber.Map{"error": "title is required"})
	}
	tags := c.FormValue("tags")
	sourceType := strings.ToLower(strings.TrimSpace(c.FormValue("source_type")))
	if sourceType == "" {
		return c.Status(400).JSON(fiber.Map{"error": "source_type is required (text | url | file)"})
	}

	var textData string
	var sourceURL string

	switch sourceType {
	case "text":
		content := strings.TrimSpace(c.FormValue("content"))
		if content == "" {
			return c.Status(400).JSON(fiber.Map{"error": "content is required for source_type=text"})
		}
		textData = utils.NormalizeWhitespace(content)

	case "url":
		url := strings.TrimSpace(c.FormValue("url"))
		if url == "" {
			return c.Status(400).JSON(fiber.Map{"error": "url is required for source_type=url"})
		}
		sourceURL = url

		resp, err := http.Get(url)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to fetch url"})
		}
		defer resp.Body.Close()

		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to read url response"})
		}

		html := string(bodyBytes)
		textData = utils.StripHTML(html)

	case "file":
		fileHeader, err := c.FormFile("file")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "file (PDF) is required for source_type=file"})
		}

		if err := os.MkdirAll("tmp", os.ModePerm); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to create tmp dir"})
		}

		tmpPath := filepath.Join("tmp", fmt.Sprintf("%d_%s", time.Now().Unix(), fileHeader.Filename))
		if err := c.SaveFile(fileHeader, tmpPath); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to save uploaded file"})
		}

		data, err := os.ReadFile(tmpPath)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to read uploaded file"})
		}

		text, err := utils.ExtractTextFromPDFBytes(data)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to extract text from pdf: " + err.Error()})
		}
		textData = text

	default:
		return c.Status(400).JSON(fiber.Map{"error": "unsupported source_type (use: text | url | file)"})
	}

	if textData == "" {
		return c.Status(400).JSON(fiber.Map{"error": "no text extracted from source"})
	}

	source := models.KnowledgeSource{
		UserID:    &userID,
		Title:     title,
		Type:      sourceType,
		URL:       sourceURL,
		Tags:      tags,
		CreatedAt: time.Now(),
	}
	if err := config.DB.Create(&source).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to save source"})
	}

	chunks := utils.SplitTextIntoChunks(textData, 800)
	saved := 0

	for _, ch := range chunks {
		ch = strings.TrimSpace(ch)
		if ch == "" {
			continue
		}
		kc := models.KnowledgeChunk{
			SourceID:   source.ID,
			UserID:     &userID,
			Content:    ch,
			TokenCount: utils.ApproxTokenCount(ch),
			CreatedAt:  time.Now(),
		}
		if err := config.DB.Create(&kc).Error; err != nil {
            return c.Status(500).JSON(fiber.Map{
                "error":   "failed to save chunk",
                "details": err.Error(),
            })
        }
		saved++
	}

	return c.JSON(fiber.Map{
		"source":       source,
		"chunks_saved": saved,
	})
}

// KnowledgeList godoc
// @Summary List knowledge sources
// @Tags Knowledge
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.KnowledgeSource
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /knowledge/list [get]
func KnowledgeList(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var sources []models.KnowledgeSource
	if err := config.DB.
		Where("user_id = ? OR user_id IS NULL", userID).
		Order("created_at DESC").
		Find(&sources).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to load sources"})
	}

	return c.JSON(sources)
}
