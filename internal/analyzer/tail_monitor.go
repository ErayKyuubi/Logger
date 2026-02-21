package analyzer

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"regexp"
	"time"

	"logger/internal/models"
)

type TailMonitorConfig struct {
	CheckInterval time.Duration
	MaxBufferSize int
}

func TailFile(ctx context.Context, logFilePath string, rules []models.Rule, alertChan chan *models.Alert) error {
	return TailFileWithConfig(ctx, logFilePath, rules, alertChan, TailMonitorConfig{
		CheckInterval: 1 * time.Second,
		MaxBufferSize: 100,
	})
}

func TailFileWithConfig(ctx context.Context, logFilePath string, rules []models.Rule, alertChan chan *models.Alert, cfg TailMonitorConfig) error {
	file, err := os.Open(logFilePath)
	if err != nil {
		return fmt.Errorf("log dosyası açılamadı: %v", err)
	}
	defer file.Close()

	// İlk okumada dosya sonundan başla, ama scanner'ı her loop'ta sıfırla
	if _, err := file.Seek(0, os.SEEK_END); err != nil {
		return fmt.Errorf("dosya sonuna gidilemedi: %v", err)
	}

	lastPosition, _ := file.Seek(0, os.SEEK_CUR)

	fmt.Printf("Real-time izleme başladı: %s\n", logFilePath)

	ticker := time.NewTicker(cfg.CheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("İzleme durduruldu: %s\n", logFilePath)
			return ctx.Err()

		case <-ticker.C:
			// Dosyayı en son pozisyondan oku
			file.Seek(lastPosition, os.SEEK_SET)
			scanner := bufio.NewScanner(file)
			lineCount := 0

			for scanner.Scan() && lineCount < cfg.MaxBufferSize {
				line := scanner.Text()
				lineCount++

				for _, rule := range rules {
					if !rule.Enabled {
						continue
					}

					if !isFileInRule(logFilePath, rule) {
						continue
					}

					if matched, err := MatchRule(line, &rule); matched && err == nil {
						alert := CreateAlert(line, logFilePath, &rule)

						select {
						case alertChan <- alert:
							fmt.Printf("[%s] %s: %s\n", alert.Level, rule.Name, line)
						default:
							fmt.Printf("Alert buffer dolu, uyarı kaybedildi\n")
						}
					}
				}
			}

			// Son pozisyonu güncelle
			if newPos, err := file.Seek(0, os.SEEK_CUR); err == nil {
				lastPosition = newPos
			}

			if err := scanner.Err(); err != nil {
				return fmt.Errorf("scanner hatası: %v", err)
			}
		}
	}
}

func TailMultipleFiles(ctx context.Context, logFiles []string, rules []models.Rule, alertChan chan *models.Alert) error {
	for _, logFile := range logFiles {
		go func(file string) {
			if err := TailFile(ctx, file, rules, alertChan); err != nil {
				fmt.Printf("Hata (%s): %v\n", file, err)
			}
		}(logFile)
	}

	<-ctx.Done()
	return nil
}

func MonitorWithTimeout(logFilePath string, rules []models.Rule, alertChan chan *models.Alert, duration time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	return TailFile(ctx, logFilePath, rules, alertChan)
}

func CreateCompiledRules(rules []models.Rule) (map[string]*regexp.Regexp, error) {
	compiled := make(map[string]*regexp.Regexp)

	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}

		regex, err := regexp.Compile(rule.Pattern)
		if err != nil {
			return nil, fmt.Errorf("pattern compile hatası '%s': %v", rule.Pattern, err)
		}

		compiled[rule.Name] = regex
	}

	return compiled, nil
}

func TailFileOptimized(ctx context.Context, logFilePath string, rules []models.Rule, compiledRules map[string]*regexp.Regexp, alertChan chan *models.Alert) error {
	file, err := os.Open(logFilePath)
	if err != nil {
		return fmt.Errorf("log dosyası açılamadı: %v", err)
	}
	defer file.Close()

	if _, err := file.Seek(0, os.SEEK_END); err != nil {
		return fmt.Errorf("dosya sonuna gidilemedi: %v", err)
	}

	fmt.Printf("Optimize izleme başladı: %s\n", logFilePath)

	scanner := bufio.NewScanner(file)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-ticker.C:
			for scanner.Scan() {
				line := scanner.Text()

				for _, rule := range rules {
					if !rule.Enabled {
						continue
					}

					if !isFileInRule(logFilePath, rule) {
						continue
					}

					if compiledRegex, ok := compiledRules[rule.Name]; ok && compiledRegex.MatchString(line) {
						alert := CreateAlert(line, logFilePath, &rule)

						select {
						case alertChan <- alert:
							fmt.Printf("[%s] %s\n", alert.Level, rule.Name)
						default:
						}
					}
				}
			}
		}
	}
}
