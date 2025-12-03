package models

import "time"

type KnowledgeChunk struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	SourceID   uint       `json:"source_id"`
	UserID     *uint      `json:"user_id"`
	Content    string     `json:"content" gorm:"type:text"`
	TokenCount int        `json:"token_count"`
	CreatedAt  time.Time  `json:"created_at"`
}
