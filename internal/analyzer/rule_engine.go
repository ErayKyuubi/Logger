package analyzer

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"logger/internal/models"
)

func MatchRule(logLine string, rule *models.Rule) (bool, error) {
	if !rule.Enabled {
		return false, nil
	}

	regex, err := regexp.Compile(rule.Pattern)
	if err != nil {
		return false, fmt.Errorf("geçersiz pattern '%s': %v", rule.Pattern, err)
	}

	return regex.MatchString(logLine), nil
}

func CreateAlert(logLine string, logFilePath string, rule *models.Rule) *models.Alert {
	alertID := fmt.Sprintf("%s_%d_%s",
		strings.ReplaceAll(logFilePath, "/", "_"),
		time.Now().UnixNano(),
		rule.Name)

	alert := &models.Alert{
		ID:        alertID,
		Timestamp: time.Now(),
		Rule:      rule.Name,
		Message:   fmt.Sprintf("Kural '%s' eşleşti", rule.Name),
		Level:     rule.AlertLevel,
		LogEntry: models.LogEntry{
			Timestamp: time.Now(),
			LogFile:   logFilePath,
			Content:   logLine,
			RawLine:   logLine,
		},
	}

	return alert
}

func IsPatternValid(pattern string) bool {
	_, err := regexp.Compile(pattern)
	return err == nil
}

func FilterAlertsByLevel(alerts []models.Alert, level string) []models.Alert {
	var filtered []models.Alert

	for _, alert := range alerts {
		if alert.Level == level {
			filtered = append(filtered, alert)
		}
	}

	return filtered
}

func CountAlertsByLevel(alerts []models.Alert) map[string]int {
	counts := make(map[string]int)
	counts["HIGH"] = 0
	counts["MEDIUM"] = 0
	counts["LOW"] = 0

	for _, alert := range alerts {
		counts[alert.Level]++
	}

	return counts
}

func GetAlertsByRule(alerts []models.Alert, ruleName string) []models.Alert {
	var filtered []models.Alert

	for _, alert := range alerts {
		if alert.Rule == ruleName {
			filtered = append(filtered, alert)
		}
	}

	return filtered
}

func CompileRulePattern(rule *models.Rule) (*regexp.Regexp, error) {
	return regexp.Compile(rule.Pattern)
}

func MatchRuleOptimized(logLine string, rule *models.Rule, compiledRegex *regexp.Regexp) bool {
	if !rule.Enabled {
		return false
	}

	return compiledRegex.MatchString(logLine)
}
