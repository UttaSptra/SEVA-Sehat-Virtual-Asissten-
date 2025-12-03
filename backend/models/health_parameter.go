package models

import "time"

type HealthParameter struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    Name      string    `json:"name"`
    Label     string    `json:"label"`
    DataType  string    `json:"data_type"` 
    MinValue  float64   `json:"min_value"`
    MaxValue  float64   `json:"max_value"`
    Required  bool      `json:"required"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}