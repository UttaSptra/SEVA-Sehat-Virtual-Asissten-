package models

type HealthLogMeta struct {
    Weight     float32 `json:"weight"`
    Height     float32 `json:"height"`
    BloodSugar float32 `json:"blood_sugar"`
}

type HealthLogRequest struct {
    Steps         int                    `json:"steps"`
    SleepHours    float32                `json:"sleep_hours"`
    HeartRate     int                    `json:"heart_rate"`
    StressLevel   int                    `json:"stress_level"`
    BloodPressure string                 `json:"blood_pressure"`
    Data          map[string]interface{} `json:"data"`
}
