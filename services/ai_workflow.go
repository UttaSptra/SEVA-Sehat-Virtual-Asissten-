package services

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"seva-backend/config"
	"seva-backend/models"
)

type Condition struct {
	Parameter string      `json:"parameter"`
	Operator  string      `json:"operator"`
	Value     interface{} `json:"value"`
}

type Effect struct {
	RiskAdd int `json:"risk_add"`
}

func getParamValue(log models.HealthLog, key string) (float64, bool) {
	switch key {
	case "steps":
		return float64(log.Steps), true
	case "sleep_hours":
		return float64(log.SleepHours), true
	case "heart_rate":
		return float64(log.HeartRate), true
	}

	if len(log.Data) > 0 {
		var m map[string]interface{}
		if err := json.Unmarshal(log.Data, &m); err == nil {
			if v, ok := m[key]; ok && v != nil {
				switch t := v.(type) {
				case float64:
					return t, true
				case float32:
					return float64(t), true
				case int:
					return float64(t), true
				case int64:
					return float64(t), true
				case string:
					if f, err := strconv.ParseFloat(t, 64); err == nil {
						return f, true
					}
				}
			}
		}
	}
	return 0, false
}

func evalCondition(cond Condition, log models.HealthLog) (bool, error) {
	val, ok := getParamValue(log, cond.Parameter)
	if !ok {
		return false, nil 
	}

	var target float64
	switch v := cond.Value.(type) {
	case float64:
		target = v
	case int:
		target = float64(v)
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			target = f
		} else {
			return false, fmt.Errorf("invalid cond value")
		}
	default:
		return false, fmt.Errorf("unsupported condition value type")
	}

	switch cond.Operator {
	case "<":
		return val < target, nil
	case "<=":
		return val <= target, nil
	case ">":
		return val > target, nil
	case ">=":
		return val >= target, nil
	case "==":
		return math.Abs(val-target) < 1e-9, nil
	case "!=":
		return math.Abs(val-target) > 1e-9, nil
	default:
		return false, fmt.Errorf("unsupported operator")
	}
}

func AnalyzeLatestHealthLog(userID uint) (models.AnalysisResult, error) {
	var res models.AnalysisResult
	var log models.HealthLog
	if err := config.DB.Where("user_id = ?", userID).Order("created_at desc").First(&log).Error; err != nil {
		return res, fmt.Errorf("no health log found")
	}

	var rules []models.AnalysisRule
	config.DB.Find(&rules)

	totalRisk := 0
	var triggered []string
	details := map[string]any{}

	for _, r := range rules {
		var cond Condition
		if err := json.Unmarshal([]byte(r.Condition), &cond); err != nil {
			continue
		}
		ok, err := evalCondition(cond, log)
		if err != nil {
			continue
		}
		if ok {
			var eff Effect
			_ = json.Unmarshal([]byte(r.Effect), &eff)
			totalRisk += eff.RiskAdd
			triggered = append(triggered, r.Name)
			details[r.Name] = map[string]any{
				"condition": cond,
				"effect":    eff,
			}
		}
	}

	if totalRisk < 0 {
		totalRisk = 0
	}
	if totalRisk > 100 {
		totalRisk = 100
	}

	level := "low"
	if totalRisk >= 60 {
		level = "high"
	} else if totalRisk >= 30 {
		level = "medium"
	}

	detailBytes, _ := json.Marshal(details)
	res = models.AnalysisResult{
		UserID:    userID,
		RiskScore: float64(totalRisk),
		RiskLevel: level,
		Factors:   strings.Join(triggered, ", "),
		Details:   string(detailBytes),
		CreatedAt: time.Now(),
	}

	if err := config.DB.Create(&res).Error; err != nil {
		return res, err
	}

	return res, nil
}

func PickRecommendation(userID uint, level string, factors string) (models.RecommendationTemplate, error) {
	var tmpl models.RecommendationTemplate
	if factors != "" {
		fList := strings.Split(factors, ",")
		for _, f := range fList {
			f = strings.TrimSpace(f)
			if f == "" {
				continue
			}
			if err := config.DB.Where("category = ? AND level = ?", f, level).First(&tmpl).Error; err == nil {
				return tmpl, nil
			}
		}
	}

	if err := config.DB.Where("category = ? AND level = ?", "general", level).First(&tmpl).Error; err == nil {
		return tmpl, nil
	}

	if err := config.DB.Where("category = ?", "general").First(&tmpl).Error; err == nil {
		return tmpl, nil
	}

	return tmpl, fmt.Errorf("no template found")
}