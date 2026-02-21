package config

import (
	"fmt"
	"logger/internal/models"
	"os"

	"gopkg.in/yaml.v2"
)

func LoadConfig(filePath string) (*models.Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("config dosyası okunamadı: %v", err)
	}

	var config models.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("YAML parse hatası: %v", err)
	}

	if err := ValidateConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

func ValidateConfig(cfg *models.Config) error {
	if len(cfg.Rules) == 0 {
		return fmt.Errorf("hiç kural tanımlanmamış")
	}

	validLevels := map[string]bool{"HIGH": true, "MEDIUM": true, "LOW": true}

	for _, rule := range cfg.Rules {
		if rule.Name == "" {
			return fmt.Errorf("kural adı boş olamaz")
		}
		if rule.Pattern == "" {
			return fmt.Errorf("pattern boş olamaz: %s", rule.Name)
		}
		if !validLevels[rule.AlertLevel] {
			return fmt.Errorf("geçersiz alert level: %s", rule.AlertLevel)
		}
	}

	return nil
}
