package main

import (
	"flag"
	"fmt"
	"os"

	"logger/internal/config"
	"logger/internal/ui"
)

func main() {
	configPath := flag.String("config", "config/default_rules.yaml", "Konfigürasyon dosyasının yolu")
	flag.Parse()

	fmt.Println("CLI Log Analiz ve Uyarı Aracı başlatılıyor...")

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		fmt.Printf("Hata: Konfigürasyon yüklenemedi: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Konfigürasyon yüklendi. %d kural tanımlanmış.\n", len(cfg.Rules))

	menu := ui.NewMenu(cfg)
	menu.Start()
}
