package models

import "time"

type LogEntry struct {
	Timestamp time.Time
	LogFile   string
	Content   string
	RawLine   string
}

type Rule struct {
	Name       string   `yaml:"name"`
	Pattern    string   `yaml:"pattern"`
	LogFiles   []string `yaml:"log_files"`
	AlertLevel string   `yaml:"alert_level"`
	Enabled    bool     `yaml:"enabled"`
}

type Alert struct {
	ID        string
	Timestamp time.Time
	Rule      string
	Message   string
	LogEntry  LogEntry
	Level     string
}

type Config struct {
	Rules                 []Rule `yaml:"rules"`
	CheckInterval         int    `yaml:"check_interval"`
	MaxBufferSize         int    `yaml:"max_buffer_size"`
	EnableRealTimeMonitor bool   `yaml:"enable_real_time_monitor"`
	ReportOutputPath      string `yaml:"report_output_path"`
}

type AnalysisResult struct {
	LogFile      string
	TotalLines   int
	MatchedCount int
	Alerts       []Alert
	Duration     time.Duration
}

type Report struct {
	GeneratedAt time.Time
	Results     []AnalysisResult
	AlertCount  int
}
