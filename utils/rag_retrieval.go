package utils

import (
	"fmt"
	"strings"

	"seva-backend/config"
	"seva-backend/models"
)

func BuildRetrievalQuery(healthContext string) string {
	lower := strings.ToLower(healthContext)

	keywords := []string{}
	if strings.Contains(lower, "tidur") || strings.Contains(lower, "sleep") {
		keywords = append(keywords, "tidur", "sleep")
	}
	if strings.Contains(lower, "stres") || strings.Contains(lower, "stress") {
		keywords = append(keywords, "stres", "stress")
	}
	if strings.Contains(lower, "tekanan darah") || strings.Contains(lower, "blood pressure") {
		keywords = append(keywords, "hipertensi", "tekanan darah")
	}
	if strings.Contains(lower, "detak jantung") || strings.Contains(lower, "heart rate") {
		keywords = append(keywords, "jantung")
	}

	if len(keywords) == 0 {
		return ""
	}
	return strings.Join(keywords, " ")
}

func RetrieveKnowledgeChunks(userID uint, query string, limit int) ([]models.KnowledgeChunk, error) {
	var chunks []models.KnowledgeChunk

	db := config.DB.Model(&models.KnowledgeChunk{})

	db = db.
		Joins("JOIN knowledge_sources ON knowledge_sources.id = knowledge_chunks.source_id").
		Where("knowledge_chunks.user_id = ? OR knowledge_chunks.user_id IS NULL", userID)

	if query != "" {
		like := "%" + strings.ToLower(query) + "%"
		db = db.Where("LOWER(knowledge_sources.tags) LIKE ? OR LOWER(knowledge_chunks.content) LIKE ?", like, like)
	}

	if err := db.
		Order("knowledge_chunks.created_at DESC").
		Limit(limit).
		Find(&chunks).Error; err != nil {
		return nil, err
	}

	return chunks, nil
}

func BuildKnowledgeContext(chunks []models.KnowledgeChunk, maxTokens int) string {
	var parts []string
	total := 0

	for i, ch := range chunks {
		toks := ch.TokenCount
		if toks == 0 {
			toks = ApproxTokenCount(ch.Content)
		}
		if total+toks > maxTokens {
			break
		}
		parts = append(parts, fmt.Sprintf("[Source %d]\n%s", i+1, ch.Content))
		total += toks
	}

	return strings.Join(parts, "\n\n")
}
