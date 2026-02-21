package analyzer

import (
	"bufio"
	"fmt"
	"logger/internal/models"
	"os"
	"strings"
	"time"
)

func AnalyzeFile(logFilePath string, rules []models.Rule) (*models.AnalysisResult, error) {
	startTime := time.Now()

	file, err := os.Open(logFilePath)
	if err != nil {
		return nil, fmt.Errorf("log dosyası açılamadı: %v", err)
	}
	defer file.Close()

	result := &models.AnalysisResult{
		LogFile: logFilePath,
		Alerts:  []models.Alert{},
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		result.TotalLines++

		for _, rule := range rules {
			if !rule.Enabled {
				continue
			}

			if !isFileInRule(logFilePath, rule) {
				continue
			}

			if matched, err := MatchRule(line, &rule); matched && err == nil {
				result.MatchedCount++

				alert := CreateAlert(line, logFilePath, &rule)
				result.Alerts = append(result.Alerts, *alert)
			}
		}
	}

	result.Duration = time.Since(startTime)
	return result, nil
}

func isFileInRule(filePath string, rule models.Rule) bool {
	for _, ruleFile := range rule.LogFiles {
		if strings.Contains(filePath, ruleFile) {
			return true
		}
		if strings.HasSuffix(filePath, strings.ReplaceAll(ruleFile, "/", "\\")) {
			return true
		}
	}
	return false
}
