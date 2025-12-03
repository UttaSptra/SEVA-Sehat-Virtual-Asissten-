package services

import (
	"fmt"
	"math"
	"strings"

	"seva-backend/models"
)

// CalculateRiskFromLog membuat score 0-100 dan level.
// Rules sederhana (dapat kamu adjust):
// - steps: >=10000 (+30), 7000-9999 (+20), 3000-6999 (+10), <3000 (+0)
// - sleep: >=7 (+25), 6-7 (+15), <6 (+5)
// - heart: 60-100 (+20), 101-120 (+10), >120 (0) or <60 (5)
// - blood pressure: if systolic >=140 or diastolic >=90 -> penalty
// - BMI (jika user.Height & user.Weight ada): BMI>=30 add penalty
func CalculateRiskFromLog(log models.HealthLog, user *models.User) (score int, level string, factors string) {
	score = 0
	var reasons []string

	// Steps
	switch {
	case log.Steps >= 10000:
		score += 30
	case log.Steps >= 7000:
		score += 20
	case log.Steps >= 3000:
		score += 10
	default:
		score += 0
		reasons = append(reasons, "low steps")
	}

	// Sleep
	if log.SleepHours >= 7 {
		score += 25
	} else if log.SleepHours >= 6 {
		score += 15
		reasons = append(reasons, "short sleep")
	} else {
		score += 5
		reasons = append(reasons, "very short sleep")
	}

	// Heart rate
	if log.HeartRate >= 60 && log.HeartRate <= 100 {
		score += 20
	} else if log.HeartRate > 100 && log.HeartRate <= 120 {
		score += 10
		reasons = append(reasons, "elevated heart rate")
	} else {
		score += 0
		reasons = append(reasons, "abnormal heart rate")
	}

	// Blood pressure parse (format "120/80")
	if log.BloodPressure != "" {
		var sys, dia int
		n, _ := fmt.Sscanf(log.BloodPressure, "%d/%d", &sys, &dia)
		if n == 2 {
			if sys >= 140 || dia >= 90 {
				// penalize
				score -= 15
				reasons = append(reasons, "high blood pressure")
			} else if sys >= 130 || dia >= 85 {
				score -= 5
				reasons = append(reasons, "borderline blood pressure")
			}
		}
	}

	// BMI if available
	if user != nil && user.Weight > 0 && user.Height > 0 {
		// height in cm expected -> convert to m
		hm := user.Height / 100.0
		if hm > 0 {
			bmi := user.Weight / (hm * hm)
			// penalize obese
			if bmi >= 30 {
				score -= 10
				reasons = append(reasons, fmt.Sprintf("high BMI(%.1f)", bmi))
			} else if bmi >= 25 {
				score -= 3
				reasons = append(reasons, fmt.Sprintf("overweight BMI(%.1f)", bmi))
			}
		}
	}

	// clamp score between 0 and 100
	score = int(math.Max(0, math.Min(100, float64(score))))

	// interpret level
	switch {
	case score >= 75:
		level = "low" // high score => low risk (we defined score as healthiness)
	case score >= 50:
		level = "medium"
	default:
		level = "high"
	}

	// factors as comma separated reasons
	if len(reasons) == 0 {
		factors = "none"
	} else {
		factors = strings.Join(reasons, ", ")
	}

	return
}
