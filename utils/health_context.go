package utils

import (
	"fmt"
	"strings"
	"encoding/json"

	"seva-backend/models"
)

func BuildHealthContext(log models.HealthLog, params []models.HealthParameter) string {
	var sb strings.Builder

	if log.SleepHours > 0 {
		sb.WriteString(fmt.Sprintf("- sleep_hours: %.1f\n", log.SleepHours))
	}
	if log.Steps > 0 {
		sb.WriteString(fmt.Sprintf("- steps: %d\n", log.Steps))
	}
	if log.StressLevel > 0 {
		sb.WriteString(fmt.Sprintf("- stress_level: %.1f\n", log.StressLevel))
	}
	if log.HeartRate > 0 {
		sb.WriteString(fmt.Sprintf("- heart_rate: %d\n", log.HeartRate))
	}
	if log.BloodPressure != "" {
		sb.WriteString(fmt.Sprintf("- blood_pressure: %s\n", log.BloodPressure))
	}

	var dyn map[string]interface{}
	if len(log.Data) > 0 {
		_ = json.Unmarshal(log.Data, &dyn)
	}

	for _, p := range params {
		if val, ok := dyn[p.Name]; ok {
			sb.WriteString(fmt.Sprintf("- %s: %v\n", p.Name, val))
		}
	}

	return sb.String()
}