package utils

import (
	"encoding/json"
	"strings"
)

type AIAnalysisPayload struct {
	RiskScore       float64  `json:"risk_score"`
	RiskLevel       string   `json:"risk_level"`
	Factors         []string `json:"factors"`
	Summary         string   `json:"summary"`
	Recommendations []string `json:"recommendations"`
}

func CleanJSONText(s string) string {
	s = strings.TrimSpace(s)
	// buang ```json ... ``` kalau ada
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```JSON")
		s = strings.TrimPrefix(s, "```")
		if i := strings.LastIndex(s, "```"); i >= 0 {
			s = s[:i]
		}
		s = strings.TrimSpace(s)
	}
	return s
}

func ParseAIAnalysis(raw string) (*AIAnalysisPayload, error) {
	clean := CleanJSONText(raw)
	var p AIAnalysisPayload
	if err := json.Unmarshal([]byte(clean), &p); err != nil {
		return nil, err
	}
	return &p, nil
}