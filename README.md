# CLI Log Analiz ve Uyarı Aracı

Sistemdeki log dosyalarını analiz eden, kural tabanlı uyarı oluşturan ve raporlar üreten bir CLI aracı.

## Özellikler

- **Dosya Bazlı Analiz:** `/var/log/auth.log`, `/var/log/syslog`, `nginx/access.log`, `ufw.log` gibi dosyaları analiz et
- **Real-time Monitoring:** Yeni satırları hemen takip et ve instant uyarı üret
- **Kural Tabanlı Tespit:** YAML ile konfigüre edilebilir kurallar
- **CSV Rapor:** Uyarıları CSV formatında dışa aktar
- **Etkileşimli Menü:** CLI arayüzle kolayca işlem yap
- **Docker Desteği:** Containerized çalışma

## Kurulum

### Docker ile (Önerilen)

```bash
cd logger
docker-compose run logger
```

## Konfigürasyon

`config/default_rules.yaml` dosyasında kuralları tanımlayın:

```yaml
rules:
  - name: "Failed Password Attack"
    pattern: "Failed password|authentication failure"
    log_files:
      - "/var/log/auth.log"
    alert_level: "HIGH"
    enabled: true

check_interval: 5
max_buffer_size: 1000
enable_real_time_monitor: true
report_output_path: "./reports/"
```

### Kural Parametreleri

| Parametre | Açıklama |
|-----------|----------|
| `name` | Kural adı |
| `pattern` | Regex pattern (örn: "error\|Error\|ERROR") |
| `log_files` | Kontrol edilecek dosyalar |
| `alert_level` | HIGH, MEDIUM, LOW |
| `enabled` | Kuralı aç/kapat |

## Kullanım

### Ana Menü

Program çalıştırıldığında menü gösterilir:

```
=====================================
    CLI Log Analiz ve Uyarı Aracı
=====================================
1. Dosya Bazlı Analiz
2. Real-time Monitoring (Tail)
3. Raporları Görüntüle
4. CSV'ye Aktar
5. Ayarlar
6. Çıkış
=====================================
```

### 1. Dosya Bazlı Analiz

Bir log dosyasını analiz et:
- Dosya yolunu girin
- Tüm eşleşmeleri göster
- Raporu kaydet (isteğe bağlı)

### 2. Real-time Monitoring

Dosyayı canlı izle:
- Yeni satırlar için instant uyarı
- Belirli süre için izle
- Uyarı sayısını göster

### 3. Raporları Görüntüle

Daha önce oluşturulan raporları listele

### 4. CSV'ye Aktar

Analiz sonuçlarını CSV dosyasına kaydet:
```
ID,Timestamp,Rule,Level,LogFile,Message,Content
```

### 5. Ayarlar

Konfigürasyon bilgilerini görüntüle

## Çıkış Formatı

### CSV Rapor

```
ID,Timestamp,Rule,Level,LogFile,Message,Content
auth_log_1706254532_Failed,2026-01-26T10:15:32Z,Failed Password,HIGH,/var/log/auth.log,"Kural 'Failed Password' eşleşti","Jan 26 10:15:32 server sshd[1234]: Failed password for root"
```

### Özet İstatistikleri

```
Toplam Uyarı: 42
HIGH: 12
MEDIUM: 18
LOW: 12
```

## Kütüphaneler

- `gopkg.in/yaml.v2` - YAML parsing
- `encoding/csv` - CSV export
