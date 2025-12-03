package models

import "time"

import "gorm.io/datatypes"

type HealthLog struct {
    ID             uint      `json:"id" gorm:"primaryKey"`
    UserID         uint      `json:"user_id"`
    SleepHours     float64   `json:"sleep_hours"`
    StressLevel    float64   `json:"stress_level"`
    Steps          float64   `json:"steps"`
    HeartRate      float64   `json:"heart_rate"`
    BloodPressure  string    `json:"blood_pressure"`

    Data           datatypes.JSON `json:"data"`  
    HealthScore    int       `json:"health_score"`
    CreatedAt      time.Time `json:"created_at"`
}

