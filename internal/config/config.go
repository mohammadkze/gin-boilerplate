package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Auth     AuthConfig
	OIDC     OIDCConfig
	Twilio   TwilioConfig
	Storage  StorageConfig
	Email    EmailConfig
}

type ServerConfig struct {
	Port        string
	Env         string
	SSL         bool
	SSLCertPath string
	SSLKeyPath  string
	LogLevel    string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type AuthConfig struct {
	AccessSecret  string
	RefreshSecret string
}

type OIDCConfig struct {
	IssuerURL    string
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type TwilioConfig struct {
	AccountSID string
	AuthToken  string
	From       string
}

type StorageConfig struct {
	Type       string // local, s3, minio
	LocalPath  string
	LocalURL   string
	S3Bucket   string
	S3Region   string
	S3AccessKey string
	S3SecretKey string
	S3Endpoint string
}

type EmailConfig struct {
	Type     string // smtp, sendgrid
	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
	From     string
	SendGridAPIKey string
}

func Load() *Config {
	_ = godotenv.Load(".env")

	return &Config{
		Server: ServerConfig{
			Port:        getEnv("PORT", "9000"),
			Env:         getEnv("ENV", "LOCAL"),
			SSL:         getEnv("SSL", "FALSE") == "TRUE",
			SSLCertPath: getEnv("SSL_CERT_PATH", "./cert/myCA.cer"),
			SSLKeyPath:  getEnv("SSL_KEY_PATH", "./cert/myCA.key"),
			LogLevel:    getEnv("LOG_LEVEL", "info"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASS", "postgres"),
			Name:     getEnv("DB_NAME", "golang_gin_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_HOST", "127.0.0.1:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       0,
		},
		Auth: AuthConfig{
			AccessSecret:  getEnv("ACCESS_SECRET", ""),
			RefreshSecret: getEnv("REFRESH_SECRET", ""),
		},
		OIDC: OIDCConfig{
			IssuerURL:    getEnv("OIDC_ISSUER_URL", ""),
			ClientID:     getEnv("OIDC_CLIENT_ID", ""),
			ClientSecret: getEnv("OIDC_CLIENT_SECRET", ""),
			RedirectURL:  getEnv("OIDC_REDIRECT_URL", "http://localhost:9000/v1/oauth/callback"),
		},
		Twilio: TwilioConfig{
			AccountSID: getEnv("TWILIO_ACCOUNT_SID", ""),
			AuthToken:  getEnv("TWILIO_AUTH_TOKEN", ""),
			From:       getEnv("TWILIO_FROM", ""),
		},
		Storage: StorageConfig{
			Type:       getEnv("STORAGE_TYPE", "local"),
			LocalPath:  getEnv("STORAGE_LOCAL_PATH", "./storage"),
			LocalURL:   getEnv("STORAGE_LOCAL_URL", "http://localhost:9000/files"),
			S3Bucket:   getEnv("S3_BUCKET", ""),
			S3Region:   getEnv("S3_REGION", ""),
			S3AccessKey: getEnv("S3_ACCESS_KEY", ""),
			S3SecretKey: getEnv("S3_SECRET_KEY", ""),
			S3Endpoint: getEnv("S3_ENDPOINT", ""),
		},
		Email: EmailConfig{
			Type:           getEnv("EMAIL_TYPE", "smtp"),
			SMTPHost:       getEnv("SMTP_HOST", ""),
			SMTPPort:       getEnvInt("SMTP_PORT", 587),
			SMTPUser:       getEnv("SMTP_USER", ""),
			SMTPPass:       getEnv("SMTP_PASS", ""),
			From:           getEnv("EMAIL_FROM", ""),
			SendGridAPIKey: getEnv("SENDGRID_API_KEY", ""),
		},
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		var n int
		if _, err := fmt.Sscanf(value, "%d", &n); err == nil {
			return n
		}
	}
	return fallback
}
