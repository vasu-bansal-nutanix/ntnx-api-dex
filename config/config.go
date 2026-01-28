package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Server struct {
		Port string
		Host string
	}
	Database struct {
		Host     string
		Port     string
		User     string
		Password string
		DBName   string
		SSLMode  string
	}
	GitHub struct {
		AppID          string
		PrivateKeyPath string
		WebhookSecret  string
		OAuthClientID  string
		OAuthSecret    string
		Token          string // Personal access token for GitHub API (list/fetch PRs)
	}
	AI struct {
		OpenAIAPIKey      string
		AnthropicAPIKey   string
		GeminiAPIKey      string
		OpenAIModel       string
		AnthropicModel    string
		GeminiModel       string
		OpenAIBaseURL     string // For OpenAI-compatible APIs
	}
}

func Load() (*Config, error) {
	// Try to load .env file, but don't fail if it doesn't exist
	_ = godotenv.Load()

	cfg := &Config{}

	// Server config
	cfg.Server.Port = getEnv("PORT", "8080")
	cfg.Server.Host = getEnv("HOST", "0.0.0.0")

	// Database config
	cfg.Database.Host = getEnv("DB_HOST", "localhost")
	cfg.Database.Port = getEnv("DB_PORT", "5432")
	cfg.Database.User = getEnv("DB_USER", "apidex")
	cfg.Database.Password = getEnv("DB_PASSWORD", "apidex")
	cfg.Database.DBName = getEnv("DB_NAME", "apidex")
	cfg.Database.SSLMode = getEnv("DB_SSLMODE", "disable")

	// GitHub config
	cfg.GitHub.AppID = getEnv("GITHUB_APP_ID", "")
	cfg.GitHub.PrivateKeyPath = getEnv("GITHUB_PRIVATE_KEY_PATH", "")
	cfg.GitHub.WebhookSecret = getEnv("GITHUB_WEBHOOK_SECRET", "")
	cfg.GitHub.OAuthClientID = getEnv("GITHUB_OAUTH_CLIENT_ID", "")
	cfg.GitHub.OAuthSecret = getEnv("GITHUB_OAUTH_SECRET", "")
	cfg.GitHub.Token = getEnv("GITHUB_TOKEN", "")

	// AI config
	cfg.AI.OpenAIAPIKey = getEnv("OPENAI_API_KEY", "")
	cfg.AI.AnthropicAPIKey = getEnv("ANTHROPIC_API_KEY", "")
	cfg.AI.GeminiAPIKey = getEnv("GEMINI_API_KEY", "")
	cfg.AI.OpenAIModel = getEnv("OPENAI_MODEL", "gpt-4o")
	cfg.AI.AnthropicModel = getEnv("ANTHROPIC_MODEL", "claude-3-5-sonnet-20241022")
	cfg.AI.GeminiModel = getEnv("GEMINI_MODEL", "gemini-1.5-flash")
	cfg.AI.OpenAIBaseURL = getEnv("OPENAI_BASE_URL", "")

	return cfg, nil
}

func (c *Config) DatabaseDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.DBName,
		c.Database.SSLMode,
	)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
