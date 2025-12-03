package models

import "time"

type AnalysisResult struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"user_id"`
	RiskScore  float64   `json:"risk_score"`
	RiskLevel  string    `json:"risk_level"`
	Factors    string    `json:"factors"`    
	Summary    string    `json:"summary"`
	Details    string    `json:"details"`   
	DailyPlan  string    `gorm:"type:text"`
	CreatedAt  time.Time `json:"created_at"`
}

