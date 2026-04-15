// Package core .
package core

import (
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v2"
)

// Config 应用配置
type Config struct {
	Coze    CozeConfig    `yaml:"coze"`
	Gateway GatewayConfig `yaml:"gateway"`
	Auth    AuthConfig    `yaml:"auth"`
}

// AuthConfig 统一认证配置
type AuthConfig struct {
	BaseURL  string `yaml:"base_url"`  // 认证服务基础URL
	Username string `yaml:"username"`  // 统一认证账号
	Password string `yaml:"password"`  // 统一认证密码
}

// CozeConfig Coze相关配置
type CozeConfig struct {
	BaseURL                string             `yaml:"api_base_url"`
	LocalStorageBaseURL    string             `yaml:"local_storage_base_url"` // local_storage 代理目标 URL
	APIKey                 string             `yaml:"api_key"`
	Timeout                time.Duration      `yaml:"timeout"`
	MaxRetries             int               `yaml:"max_retries"`
	RateLimit              RateLimitConfig   `yaml:"rate_limit"`
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	RequestsPerSecond int `yaml:"requests_per_second"`
	Burst             int `yaml:"burst"`
}

// GatewayConfig 网关配置
type GatewayConfig struct {
	ListenAddress string     `yaml:"listen_address"`
	CORS          CORSConfig `yaml:"cors"`
}

// CORSConfig CORS配置
type CORSConfig struct {
	AllowedOrigins []string `yaml:"allowed_origins"`
	AllowedMethods []string `yaml:"allowed_methods"`
}

// LoadConfig 从YAML文件加载配置，并使用环境变量覆盖
func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// 使用环境变量覆盖配置
	applyEnvOverrides(&config)

	return &config, nil
}

// applyEnvOverrides 使用环境变量覆盖配置值
func applyEnvOverrides(config *Config) {
	// Coze 配置
	if v := os.Getenv("COZE_API_BASE_URL"); v != "" {
		config.Coze.BaseURL = v
	}
	if v := os.Getenv("COZE_LOCAL_STORAGE_BASE_URL"); v != "" {
		config.Coze.LocalStorageBaseURL = v
	}
	if v := os.Getenv("COZE_API_KEY"); v != "" {
		config.Coze.APIKey = v
	}
	if v := os.Getenv("COZE_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			config.Coze.Timeout = d
		}
	}
	if v := os.Getenv("COZE_MAX_RETRIES"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			config.Coze.MaxRetries = i
		}
	}
	if v := os.Getenv("COZE_RATE_LIMIT_RPS"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			config.Coze.RateLimit.RequestsPerSecond = i
		}
	}
	if v := os.Getenv("COZE_RATE_LIMIT_BURST"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			config.Coze.RateLimit.Burst = i
		}
	}

	// Gateway 配置
	if v := os.Getenv("GATEWAY_LISTEN_ADDRESS"); v != "" {
		config.Gateway.ListenAddress = v
	}
	if v := os.Getenv("GATEWAY_CORS_ORIGINS"); v != "" {
		config.Gateway.CORS.AllowedOrigins = strings.Split(v, ",")
	}
	if v := os.Getenv("GATEWAY_CORS_METHODS"); v != "" {
		config.Gateway.CORS.AllowedMethods = strings.Split(v, ",")
	}

	// Auth 配置
	if v := os.Getenv("COZE_AUTH_BASE_URL"); v != "" {
		config.Auth.BaseURL = v
	}
	if v := os.Getenv("COZE_AUTH_USERNAME"); v != "" {
		config.Auth.Username = v
	}
	if v := os.Getenv("COZE_AUTH_PASSWORD"); v != "" {
		config.Auth.Password = v
	}
}

