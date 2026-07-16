package configs

import (
	"os"
	"strconv"
)

type Config struct {
	Port        string
	DBDriver    string // postgres | sqlite
	DatabaseURL string
	DBPath      string // sqlite fallback path
	RedisURL    string
	JWTSecret   string
	SeedData    bool
	StaticDir   string
	DocsDir     string

	// Integrations / advanced features
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
	SlackWebhook string
	TeamsWebhook string
	OpenAIAPIKey string
	OpenAIModel  string
	AppBaseURL   string
}

func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8094"),
		DBDriver:    getEnv("DB_DRIVER", "sqlite"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://agile:agile@localhost:5432/agilesprint?sslmode=disable"),
		DBPath:      getEnv("DB_PATH", "agilesprint.db"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:   getEnv("JWT_SECRET", "agilesprint-dev-secret-change-me"),
		SeedData:    getEnvBool("SEED_DATA", true),
		StaticDir:   getEnv("STATIC_DIR", "ui"),
		DocsDir:     getEnv("DOCS_DIR", "docs"),

		SMTPHost:     getEnv("SMTP_HOST", ""),
		SMTPPort:     getEnv("SMTP_PORT", "587"),
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", "AgileSprint <noreply@agilesprint.local>"),
		SlackWebhook: getEnv("SLACK_WEBHOOK_URL", ""),
		TeamsWebhook: getEnv("TEAMS_WEBHOOK_URL", ""),
		OpenAIAPIKey: getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:  getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		AppBaseURL:   getEnv("APP_BASE_URL", "http://localhost:8094"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
