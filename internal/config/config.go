package config

import (
	"github.com/spf13/viper"
	"log"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Email    EmailConfig    `mapstructure:"email"`
	AI       AIConfig       `mapstructure:"ai"`
	Webhook  WebhookConfig  `mapstructure:"webhook_secrets"`
	Crypto   CryptoConfig   `mapstructure:"encryption"`
}

type ServerConfig struct {
	Port    string `mapstructure:"port"`
	BaseURL string `mapstructure:"base_url"`
}

type DatabaseConfig struct {
	DSN string `mapstructure:"dsn"`
}

type JWTConfig struct {
	Secret         string `mapstructure:"secret"`
	ExpiresInHours int    `mapstructure:"expires_in_hours"`
}

type EmailConfig struct {
	SMTPHost       string `mapstructure:"smtp_host"`
	SMTPPort       int    `mapstructure:"smtp_port"`
	SenderEmail    string `mapstructure:"sender_email"`
	SenderPassword string `mapstructure:"sender_password"`
}

type AIConfig struct {
	GeminiAPIKey string `mapstructure:"gemini_api_key"`
}

type WebhookConfig struct {
	GitHub string `mapstructure:"github"`
	GitLab string `mapstructure:"gitlab"`
}

type CryptoConfig struct {
	AESKey string `mapstructure:"aes_key"`
}

// Cfg 是一个全局可访问的配置实例
var Cfg *Config

// LoadConfig 从文件/环境加载配置
func LoadConfig() {
	viper.AddConfigPath("./configs") // 查找 configs 目录
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AutomaticEnv() // 允许环境变量覆盖

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	if err := viper.Unmarshal(&Cfg); err != nil {
		log.Fatalf("Unable to decode config into struct, %v", err)
	}

	// 关键配置验证
	if Cfg.JWT.Secret == "" || len(Cfg.JWT.Secret) < 32 {
		log.Fatalln("FATAL: JWT secret is not set or is too short (must be >= 32 chars)")
	}
	if Cfg.Crypto.AESKey == "" || len(Cfg.Crypto.AESKey) != 32 {
		log.Fatalln("FATAL: Encryption AES key is not set or is not 32 chars long")
	}
	if Cfg.AI.GeminiAPIKey == "" {
		log.Println("WARNING: AI.GeminiAPIKey is not set.")
	}
	if Cfg.Email.SenderPassword == "" {
		log.Println("WARNING: Email.SenderPassword is not set. Email verification will fail.")
	}

	log.Println("Configuration loaded successfully.")
}
