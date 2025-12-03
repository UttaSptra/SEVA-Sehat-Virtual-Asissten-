package models

import "time"

type KnowledgeSource struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    *uint      `json:"user_id"` // null = global
	Title     string     `json:"title"`
	Type      string     `json:"type"` // text | url | file | pdf
	URL       string     `json:"url"`
	Tags      string     `json:"tags"`
	CreatedAt time.Time  `json:"created_at"`
}
