package models

import "time"

type RecommendationTemplate struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    Category  string    `json:"category"` 
    Level     string    `json:"level"`    
    Template  string    `json:"template"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}