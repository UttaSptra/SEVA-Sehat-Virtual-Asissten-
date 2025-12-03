package models

import "time"

type Risk struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id"`
	Score     float64   `json:"score"`        
	Level     string    `json:"level"`        
	Factors   string    `json:"factors"`      
	CreatedAt time.Time `json:"created_at"`
}
