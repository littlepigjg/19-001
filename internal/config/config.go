// Package config 负责加载与管理冷链物流温控监控系统的运行时配置。
//
// 配置来源支持两层：环境变量优先，其次为可选的 JSON 配置文件。
// 本包仅使用 Go 标准库，不依赖任何第三方组件。
package config

import (
	"encoding/json"
	"os"
	"strconv"
	"time"
)

// Config 是系统运行所需的全部配置聚合体。
type Config struct {
	Server ServerConfig `json:"server"`
	Data   DataConfig   `json:"data"`
	Log    LogConfig    `json:"log"`
	Alert  AlertConfig  `json:"alert"`
}

// ServerConfig 描述 HTTP 服务的监听与超时相关配置。
type ServerConfig struct {
	// Port 为 HTTP 服务监听端口。
	Port string `json:"port"`
	// ReadTimeout 为读取整个请求的超时时间。
	ReadTimeout time.Duration `json:"read_timeout"`
	// WriteTimeout 为写出响应的超时时间。
	WriteTimeout time.Duration `json:"write_timeout"`
	// IdleTimeout 为连接空闲超时时间。
	IdleTimeout time.Duration `json:"idle_timeout"`
	// ShutdownTimeout 为优雅关闭等待时间。
	ShutdownTimeout time.Duration `json:"shutdown_timeout"`
	// MaxHeaderBytes 限制请求头大小。
	MaxHeaderBytes int `json:"max_header_bytes"`
}

// DataConfig 描述本地 JSON 持久化相关的配置。
type DataConfig struct {
	// Dir 为数据文件存放目录。
	Dir string `json:"dir"`
	// FileMode 为创建数据文件时使用的权限位。
	FileMode os.FileMode `json:"file_mode"`
}

// LogConfig 描述结构化日志的配置。
type LogConfig struct {
	// Level 为日志级别：debug / info / warn / error。
	Level string `json:"level"`
	// Format 为输出格式：json / text。
	Format string `json:"format"`
	// Output 为输出目标：stdout / stderr / 文件路径。
	Output string `json:"output"`
}

// AlertConfig 描述后台告警扫描引擎的配置。
type AlertConfig struct {
	// Enabled 是否开启后台告警扫描。
	Enabled bool `json:"enabled"`
	// Interval 为扫描周期。
	Interval time.Duration `json:"interval"`
	// LookbackWindow 为每次扫描回溯的温度记录时间窗口。
	LookbackWindow time.Duration `json:"lookback_window"`
}

// Default 返回一组可安全启动的默认配置。
func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Port:            "8080",
			ReadTimeout:     10 * time.Second,
			WriteTimeout:    30 * time.Second,
			IdleTimeout:     60 * time.Second,
			ShutdownTimeout: 10 * time.Second,
			MaxHeaderBytes:  1 << 20,
		},
		Data: DataConfig{
			Dir:      "data",
			FileMode: 0o644,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		},
		Alert: AlertConfig{
			Enabled:        true,
			Interval:       30 * time.Second,
			LookbackWindow: 5 * time.Minute,
		},
	}
}

// Load 从可选配置文件与环境中加载配置。
// 若配置文件路径为空或读取失败，则回退到默认值并叠加环境变量。
func Load(filePath string) (*Config, error) {
	cfg := Default()

	if filePath != "" {
		if err := loadFromFile(cfg, filePath); err != nil {
			// 配置文件缺失或损坏不应阻止服务启动，返回错误由调用方决定是否继续。
			return nil, err
		}
	}

	applyEnv(cfg)
	return cfg, nil
}

// loadFromFile 从指定 JSON 文件覆盖默认配置。
func loadFromFile(cfg *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// 使用临时结构避免 time.Duration 无法直接反序列化的问题，
	// 这里仅覆盖基本字段，时间相关字段由环境变量控制。
	type fileConfig struct {
		Server struct {
			Port string `json:"port"`
		} `json:"server"`
		Data struct {
			Dir string `json:"dir"`
		} `json:"data"`
		Log struct {
			Level  string `json:"level"`
			Format string `json:"format"`
		} `json:"log"`
	}
	var fc fileConfig
	if err := json.Unmarshal(data, &fc); err != nil {
		return err
	}
	if fc.Server.Port != "" {
		cfg.Server.Port = fc.Server.Port
	}
	if fc.Data.Dir != "" {
		cfg.Data.Dir = fc.Data.Dir
	}
	if fc.Log.Level != "" {
		cfg.Log.Level = fc.Log.Level
	}
	if fc.Log.Format != "" {
		cfg.Log.Format = fc.Log.Format
	}
	return nil
}

// applyEnv 将环境变量覆盖到配置上。
func applyEnv(cfg *Config) {
	cfg.Server.Port = getEnv("SERVER_PORT", cfg.Server.Port)
	cfg.Data.Dir = getEnv("DATA_DIR", cfg.Data.Dir)
	cfg.Log.Level = getEnv("LOG_LEVEL", cfg.Log.Level)
	cfg.Log.Format = getEnv("LOG_FORMAT", cfg.Log.Format)
	cfg.Log.Output = getEnv("LOG_OUTPUT", cfg.Log.Output)

	if v := getEnv("SERVER_READ_TIMEOUT", ""); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Server.ReadTimeout = d
		}
	}
	if v := getEnv("SERVER_WRITE_TIMEOUT", ""); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Server.WriteTimeout = d
		}
	}
	if v := getEnv("SERVER_SHUTDOWN_TIMEOUT", ""); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Server.ShutdownTimeout = d
		}
	}
	if v := getEnv("ALERT_INTERVAL", ""); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Alert.Interval = d
		}
	}
	if v := getEnv("ALERT_ENABLED", ""); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Alert.Enabled = b
		}
	}
}

// getEnv 读取环境变量，若为空则返回默认值。
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
