package report

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"

	"logger/internal/models"
)

func ExportAlertsToCSV(filePath string, alerts []models.Alert) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("CSV dosyası oluşturulamadı: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"ID",
		"Timestamp",
		"Rule",
		"Level",
		"LogFile",
		"Message",
		"Content",
	}

	if err := writer.Write(header); err != nil {
		return fmt.Errorf("header yazılamadı: %v", err)
	}

	for _, alert := range alerts {
		row := []string{
			alert.ID,
			alert.Timestamp.Format(time.RFC3339),
			alert.Rule,
			alert.Level,
			alert.LogEntry.LogFile,
			alert.Message,
			alert.LogEntry.Content,
		}

		if err := writer.Write(row); err != nil {
			return fmt.Errorf("satır yazılamadı: %v", err)
		}
	}

	return nil
}

func ExportAnalysisResultToCSV(filePath string, result *models.AnalysisResult) error {
	if len(result.Alerts) == 0 {
		return fmt.Errorf("hiç uyarı yok, export edilecek veri yok")
	}

	return ExportAlertsToCSV(filePath, result.Alerts)
}

func ExportReportToCSV(filePath string, report *models.Report) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("CSV dosyası oluşturulamadı: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"ID",
		"Timestamp",
		"Rule",
		"Level",
		"LogFile",
		"Message",
		"Content",
		"AnalyzedFile",
	}

	if err := writer.Write(header); err != nil {
		return fmt.Errorf("header yazılamadı: %v", err)
	}

	for _, result := range report.Results {
		for _, alert := range result.Alerts {
			row := []string{
				alert.ID,
				alert.Timestamp.Format(time.RFC3339),
				alert.Rule,
				alert.Level,
				alert.LogEntry.LogFile,
				alert.Message,
				alert.LogEntry.Content,
				result.LogFile,
			}

			if err := writer.Write(row); err != nil {
				return fmt.Errorf("satır yazılamadı: %v", err)
			}
		}
	}

	return nil
}

func AlertsToCSVString(alerts []models.Alert) (string, error) {
	file, err := os.CreateTemp("", "alerts_*.csv")
	if err != nil {
		return "", fmt.Errorf("temp dosya oluşturulamadı: %v", err)
	}
	defer os.Remove(file.Name())

	writer := csv.NewWriter(file)

	header := []string{
		"ID",
		"Timestamp",
		"Rule",
		"Level",
		"LogFile",
		"Message",
		"Content",
	}

	if err := writer.Write(header); err != nil {
		return "", fmt.Errorf("header yazılamadı: %v", err)
	}

	for _, alert := range alerts {
		row := []string{
			alert.ID,
			alert.Timestamp.Format(time.RFC3339),
			alert.Rule,
			alert.Level,
			alert.LogEntry.LogFile,
			alert.Message,
			alert.LogEntry.Content,
		}

		if err := writer.Write(row); err != nil {
			return "", fmt.Errorf("satır yazılamadı: %v", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", fmt.Errorf("flush hatası: %v", err)
	}

	file.Close()

	content, err := os.ReadFile(file.Name())
	if err != nil {
		return "", fmt.Errorf("dosya okunamadı: %v", err)
	}

	return string(content), nil
}

func MergeAndExport(filePath string, results []models.AnalysisResult) error {
	if len(results) == 0 {
		return fmt.Errorf("hiç analiz sonucu yok")
	}

	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("CSV dosyası oluşturulamadı: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"ID",
		"Timestamp",
		"Rule",
		"Level",
		"LogFile",
		"Message",
		"Content",
	}

	if err := writer.Write(header); err != nil {
		return fmt.Errorf("header yazılamadı: %v", err)
	}

	for _, result := range results {
		for _, alert := range result.Alerts {
			row := []string{
				alert.ID,
				alert.Timestamp.Format(time.RFC3339),
				alert.Rule,
				alert.Level,
				alert.LogEntry.LogFile,
				alert.Message,
				alert.LogEntry.Content,
			}

			if err := writer.Write(row); err != nil {
				return fmt.Errorf("satır yazılamadı: %v", err)
			}
		}
	}

	return nil
}

func ExportWithSummary(filePath string, alerts []models.Alert) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("CSV dosyası oluşturulamadı: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	highCount := 0
	mediumCount := 0
	lowCount := 0

	for _, alert := range alerts {
		switch alert.Level {
		case "HIGH":
			highCount++
		case "MEDIUM":
			mediumCount++
		case "LOW":
			lowCount++
		}
	}

	summaryHeader := []string{"OZET ISTATISTIKLERI"}
	writer.Write(summaryHeader)

	writer.Write([]string{"Toplam Uyarı", strconv.Itoa(len(alerts))})
	writer.Write([]string{"HIGH Seviye", strconv.Itoa(highCount)})
	writer.Write([]string{"MEDIUM Seviye", strconv.Itoa(mediumCount)})
	writer.Write([]string{"LOW Seviye", strconv.Itoa(lowCount)})
	writer.Write([]string{"Rapor Tarihi", time.Now().Format(time.RFC3339)})

	writer.Write([]string{})

	header := []string{
		"ID",
		"Timestamp",
		"Rule",
		"Level",
		"LogFile",
		"Message",
		"Content",
	}

	if err := writer.Write(header); err != nil {
		return fmt.Errorf("header yazılamadı: %v", err)
	}

	for _, alert := range alerts {
		row := []string{
			alert.ID,
			alert.Timestamp.Format(time.RFC3339),
			alert.Rule,
			alert.Level,
			alert.LogEntry.LogFile,
			alert.Message,
			alert.LogEntry.Content,
		}

		if err := writer.Write(row); err != nil {
			return fmt.Errorf("satır yazılamadı: %v", err)
		}
	}

	return nil
}
