package ui

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"logger/internal/analyzer"
	"logger/internal/models"
	"logger/internal/report"
)

type Menu struct {
	Config *models.Config
	Reader *bufio.Reader
}

func NewMenu(cfg *models.Config) *Menu {
	return &Menu{
		Config: cfg,
		Reader: bufio.NewReader(os.Stdin),
	}
}

func (m *Menu) Start() {
	for {
		m.ShowMainMenu()
		choice := m.ReadInput("Seçiminiz: ")

		switch choice {
		case "1":
			m.AnalyzeFileMenu()
		case "2":
			m.TailMonitorMenu()
		case "3":
			m.ViewReportsMenu()
		case "4":
			m.ExportMenu()
		case "5":
			m.SettingsMenu()
		case "6":
			fmt.Println("Çıkılıyor...")
			return
		default:
			fmt.Println("Geçersiz seçim. Lütfen tekrar deneyin.")
		}

		fmt.Println()
	}
}

func (m *Menu) ShowMainMenu() {
	fmt.Println("=====================================")
	fmt.Println("    CLI Log Analiz ve Uyarı Aracı")
	fmt.Println("=====================================")
	fmt.Println("1. Dosya Bazlı Analiz")
	fmt.Println("2. Real-time Monitoring")
	fmt.Println("3. Raporları Görüntüle")
	fmt.Println("4. CSV'ye Aktar")
	fmt.Println("5. Ayarlar")
	fmt.Println("6. Çıkış")
	fmt.Println("=====================================")
}

func (m *Menu) AnalyzeFileMenu() {
	fmt.Println("\n=== Dosya Bazlı Analiz ===")

	filePath := m.ReadInput("Log dosyasının yolunu girin: ")

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Printf("Hata: Dosya bulunamadı: %s\n", filePath)
		return
	}

	fmt.Println("Analiz başlanıyor...")

	startTime := time.Now()
	result, err := analyzer.AnalyzeFile(filePath, m.Config.Rules)
	if err != nil {
		fmt.Printf("Analiz hatası: %v\n", err)
		return
	}

	m.ShowAnalysisResult(result)
	fmt.Printf("Analiz süresi: %v\n", time.Since(startTime))

	save := m.ReadInput("Raporu kaydetmek istiyorsunuz (E/H)? ")
	if strings.ToUpper(save) == "E" {
		m.SaveAnalysisReport(result)
	}
}

func (m *Menu) TailMonitorMenu() {
	fmt.Println("\n=== Real-time Monitoring ===")

	filePath := m.ReadInput("Izlemek istediginiz log dosyasının yolunu girin: ")

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Printf("Hata: Dosya bulunamadı: %s\n", filePath)
		return
	}

	durationStr := m.ReadInput("Izleme süresi (dakika, örn: 5): ")
	var duration time.Duration
	_, err := fmt.Sscanf(durationStr, "%d", &duration)
	if err != nil {
		fmt.Println("Geçersiz süre, 5 dakika olarak ayarlanıyor...")
		duration = 5
	}
	duration *= time.Minute

	fmt.Printf("Dosya izleniyor: %s (Süre: %v)\n", filePath, duration)
	fmt.Println("Uyarılar gösterilecek. Çıkmak için Ctrl+C basın.")

	alertChan := make(chan *models.Alert, 100)

	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	go func() {
		if err := analyzer.TailFile(ctx, filePath, m.Config.Rules, alertChan); err != nil {
			if err != context.DeadlineExceeded {
				fmt.Printf("Hata: %v\n", err)
			}
		}
	}()

	alertCount := 0
	for {
		select {
		case alert := <-alertChan:
			alertCount++
			fmt.Printf("\n[%s] %s\n", alert.Level, alert.Rule)
			fmt.Printf("Dosya: %s\n", alert.LogEntry.LogFile)
			fmt.Printf("Zaman: %s\n", alert.Timestamp.Format("2006-01-02 15:04:05"))
			fmt.Printf("İçerik: %s\n", alert.LogEntry.Content)
			fmt.Println("---")

		case <-ctx.Done():
			fmt.Printf("\nIzleme tamamlandı. Toplam %d uyarı bulundu.\n", alertCount)
			return
		}
	}
}

func (m *Menu) ViewReportsMenu() {
	fmt.Println("\n=== Raporları Görüntüle ===")

	reportPath := m.Config.ReportOutputPath
	if reportPath == "" {
		reportPath = "./reports/"
	}

	entries, err := os.ReadDir(reportPath)
	if err != nil {
		fmt.Printf("Rapor klasörü okunamadı: %v\n", err)
		return
	}

	if len(entries) == 0 {
		fmt.Println("Hiç rapor bulunamadı.")
		return
	}

	fmt.Println("\nMevcut Raporlar:")
	for i, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, _ := entry.Info()
		fmt.Printf("%d. %s (%.2f KB, %s)\n", i+1, entry.Name(), float64(info.Size())/1024, info.ModTime().Format("2006-01-02 15:04"))
	}
}

func (m *Menu) ExportMenu() {
	fmt.Println("\n=== CSV'ye Aktar ===")

	filePath := m.ReadInput("Log dosyasının yolunu girin: ")

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Printf("Hata: Dosya bulunamadı: %s\n", filePath)
		return
	}

	fmt.Println("Analiz başlanıyor...")
	result, err := analyzer.AnalyzeFile(filePath, m.Config.Rules)
	if err != nil {
		fmt.Printf("Analiz hatası: %v\n", err)
		return
	}

	outputFile := m.ReadInput("Çıkış dosyasının adını girin (örn: report.csv): ")
	if outputFile == "" {
		outputFile = "report.csv"
	}

	reportPath := m.Config.ReportOutputPath
	if reportPath == "" {
		reportPath = "./reports/"
	}

	if err := os.MkdirAll(reportPath, os.ModePerm); err != nil {
		fmt.Printf("Rapor klasörü oluşturulamadı: %v\n", err)
		return
	}

	fullPath := filepath.Join(reportPath, outputFile)

	if err := report.ExportAnalysisResultToCSV(fullPath, result); err != nil {
		fmt.Printf("Dışa aktarma hatası: %v\n", err)
		return
	}

	fmt.Printf("Başarılı! CSV dosyası kaydedildi: %s\n", fullPath)
	fmt.Printf("Toplam %d uyarı dışa aktarıldı.\n", len(result.Alerts))
}

func (m *Menu) SettingsMenu() {
	fmt.Println("\n=== Ayarlar ===")
	fmt.Printf("Kurallar: %d\n", len(m.Config.Rules))
	fmt.Printf("Kontrol Aralığı: %d saniye\n", m.Config.CheckInterval)
	fmt.Printf("Maksimum Buffer Boyutu: %d\n", m.Config.MaxBufferSize)
	fmt.Printf("Real-time Monitoring: %v\n", m.Config.EnableRealTimeMonitor)
	fmt.Printf("Rapor Yolu: %s\n", m.Config.ReportOutputPath)

	fmt.Println("\nKurallar:")
	for i, rule := range m.Config.Rules {
		status := "Kapalı"
		if rule.Enabled {
			status = "Açık"
		}
		fmt.Printf("%d. %s (%s) - Pattern: %s\n", i+1, rule.Name, status, rule.Pattern)
	}
}

func (m *Menu) ShowAnalysisResult(result *models.AnalysisResult) {
	fmt.Println("\n=== Analiz Sonuçları ===")
	fmt.Printf("Dosya: %s\n", result.LogFile)
	fmt.Printf("Toplam Satır: %d\n", result.TotalLines)
	fmt.Printf("Eşleşen Satır: %d\n", result.MatchedCount)
	fmt.Printf("Bulunan Uyarı: %d\n", len(result.Alerts))

	if len(result.Alerts) > 0 {
		fmt.Println("\nUyarılar:")
		highCount, mediumCount, lowCount := 0, 0, 0

		for _, alert := range result.Alerts {
			fmt.Printf("\n  [%s] %s\n", alert.Level, alert.Rule)
			fmt.Printf("  Zaman: %s\n", alert.Timestamp.Format("2006-01-02 15:04:05"))
			fmt.Printf("  İçerik: %s\n", alert.LogEntry.Content)

			switch alert.Level {
			case "HIGH":
				highCount++
			case "MEDIUM":
				mediumCount++
			case "LOW":
				lowCount++
			}
		}

		fmt.Println("\nÖzet:")
		fmt.Printf("HIGH: %d, MEDIUM: %d, LOW: %d\n", highCount, mediumCount, lowCount)
	}
}

func (m *Menu) SaveAnalysisReport(result *models.AnalysisResult) {
	reportPath := m.Config.ReportOutputPath
	if reportPath == "" {
		reportPath = "./reports/"
	}

	if err := os.MkdirAll(reportPath, os.ModePerm); err != nil {
		fmt.Printf("Rapor klasörü oluşturulamadı: %v\n", err)
		return
	}

	fileName := fmt.Sprintf("report_%s.csv", time.Now().Format("20060102_150405"))
	fullPath := filepath.Join(reportPath, fileName)

	if err := report.ExportAnalysisResultToCSV(fullPath, result); err != nil {
		fmt.Printf("Rapor kaydedilemedi: %v\n", err)
		return
	}

	fmt.Printf("Rapor kaydedildi: %s\n", fullPath)
}

func (m *Menu) ReadInput(prompt string) string {
	fmt.Print(prompt)
	input, _ := m.Reader.ReadString('\n')
	return strings.TrimSpace(input)
}
