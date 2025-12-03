package models

import "time"

type AnalysisRule struct {
    ID          uint      `gorm:"primaryKey" json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description"`
    Condition   string    `json:"condition"` 
    Effect      string    `json:"effect"`    
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}