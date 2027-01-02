package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	DBSSLMode     string
	DBSSLRootCert string
	Environment   string

	RazorpayKeyID         string
	RazorpayKeySecret     string
	RazorpayWebhookSecret string

	SMTPHost      string
	SMTPPort      string
	SMTPUser      string
	SMTPPass      string
	EmailFrom     string
	KafkaBrokers  string
	KafkaTopic    string
	KafkaDLQTopic string
}

var AppConfig Config

func LoadConfig() {
	envLocations := []string{
		".env",
		"../config/.env",
		// "../../config/.env",
	}

	for _, location := range envLocations {
		if err := godotenv.Load(location); err == nil {
			break
		}
	}

	AppConfig = Config{
		DBHost:        getEnvWithDefault("DB_HOST", "localhost"),
		DBPort:        getEnvWithDefault("DB_PORT", "5432"),
		DBUser:        getEnvWithDefault("DB_USER", "postgres"),
		DBPassword:    os.Getenv("DB_PASSWORD"),
		DBName:        getEnvWithDefault("DB_NAME", "postgres"),
		DBSSLMode:     getEnvWithDefault("DB_SSLMODE", "disable"),
		DBSSLRootCert: os.Getenv("DB_SSLROOTCERT"),
		Environment:   strings.ToLower(getEnvWithDefault("APP_ENV", "development")),

		RazorpayKeyID:         os.Getenv("RazorpayKeyID"),
		RazorpayKeySecret:     os.Getenv("RazorpayKeySecret"),
		RazorpayWebhookSecret: os.Getenv("RAZORPAY_WEBHOOK_SECRET"),

		SMTPHost:  getEnvWithDefault("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:  getEnvWithDefault("SMTP_PORT", "587"),
		SMTPUser:  os.Getenv("SMTP_USER"),
		SMTPPass:  os.Getenv("SMTP_PASS"),
		EmailFrom: os.Getenv("EMAIL_FROM"),

		KafkaBrokers:  getEnvWithDefault("KAFKA_BROKERS", "127.0.0.1:9092"),
		KafkaTopic:    getEnvWithDefault("KAFKA_TOPIC", "admissions.payments"),
		KafkaDLQTopic: getEnvWithDefault("KAFKA_DLQ_TOPIC", "admissions.payments.dlq"),
	}
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func GetDBConnString() (string, error) {
	if strings.TrimSpace(AppConfig.DBPassword) == "" {
		return "", fmt.Errorf("DB_PASSWORD must be set")
	}

	mode := strings.ToLower(strings.TrimSpace(AppConfig.DBSSLMode))
	allowedModes := map[string]bool{
		"disable":     true,
		"require":     true,
		"verify-ca":   true,
		"verify-full": true,
	}
	if !allowedModes[mode] {
		return "", fmt.Errorf("unsupported DB_SSLMODE %q", AppConfig.DBSSLMode)
	}

	if AppConfig.Environment == "production" && (mode == "disable" || mode == "require") {
		return "", fmt.Errorf("DB_SSLMODE=%s is insecure in production; use verify-full", mode)
	}
	if (mode == "verify-full" || mode == "verify-ca") && strings.TrimSpace(AppConfig.DBSSLRootCert) == "" {
		return "", fmt.Errorf("DB_SSLROOTCERT must be set when DB_SSLMODE=%s", mode)
	}

	dsn := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(AppConfig.DBUser, AppConfig.DBPassword),
		Host:   net.JoinHostPort(AppConfig.DBHost, AppConfig.DBPort),
		Path:   "/" + AppConfig.DBName,
	}
	query := dsn.Query()
	query.Set("sslmode", mode)
	if AppConfig.DBSSLRootCert != "" {
		query.Set("sslrootcert", AppConfig.DBSSLRootCert)
	}
	dsn.RawQuery = query.Encode()
	return dsn.String(), nil
}
