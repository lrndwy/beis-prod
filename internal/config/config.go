package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment string
	Port        string
	Host        string
	JWTSecret   string
	Database    DatabaseConfig
	CORS        CORSConfig
	Security    SecurityConfig
	Cron        CronConfig
	Auth        AuthConfig
	Apify       ApifyConfig
}

type DatabaseConfig struct {
	// URL connection string, e.g. postgresql://user:pass@host:port/dbname?sslmode=disable
	URL      string
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type CORSConfig struct {
	AllowedOrigins []string
}

type SecurityConfig struct {
	PasswordMinLength int
	JWTExpiry         time.Duration
	RefreshExpiry     time.Duration
	MaxLoginAttempts  int
	LockoutDuration   time.Duration
}

type CronConfig struct {
	RunOnStartup bool
}

type AuthConfig struct {
	ExternalHost string
}

type ApifyConfig struct {
	APIToken               string
	FacebookScrapingLimit  int
	InstagramScrapingLimit int
	TwitterScrapingLimit   int
	TikTokScrapingLimit    int
}

func Load() *Config {
	return &Config{
		Environment: getEnv("ENVIRONMENT", "development"),
		Port:        getEnv("PORT", "8080"),
		Host:        getEnv("HOST", "http://localhost"),
		JWTSecret:   getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-this-in-production"),
		Database: DatabaseConfig{
			URL:      getEnv("DATABASE_URL", ""),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "password"),
			Name:     getEnv("DB_NAME", "your_app_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		CORS: CORSConfig{
			AllowedOrigins: parseCORSOrigins(getEnv("CORS_ORIGINS", "http://localhost:3000,http://localhost:8080")),
		},
		Security: SecurityConfig{
			PasswordMinLength: 8,
			JWTExpiry:         15 * time.Minute,
			RefreshExpiry:     7 * 24 * time.Hour,
			MaxLoginAttempts:  5,
			LockoutDuration:   30 * time.Minute,
		},
		Cron: CronConfig{
			RunOnStartup: getEnv("CRON_RUN_ON_STARTUP", "true") == "true",
		},
		Auth: AuthConfig{
			ExternalHost: getEnv("AUTH_EXTERNAL_HOST", "http://36.67.50.231:3100"),
		},
		Apify: ApifyConfig{
			APIToken:               getApifyToken(),
			FacebookScrapingLimit:  getEnvAsInt("FACEBOOK_SCRAPING_LIMIT", 20),
			InstagramScrapingLimit: getEnvAsInt("INSTAGRAM_SCRAPING_LIMIT", 20),
			TwitterScrapingLimit:   getEnvAsInt("TWITTER_SCRAPING_LIMIT", 20),
			TikTokScrapingLimit:    getEnvAsInt("TIKTOK_SCRAPING_LIMIT", 20),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets environment variable as integer with default value
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getApifyToken mencoba mengambil token dari berbagai environment variable untuk backward compatibility
func getApifyToken() string {
	// Prioritas: APIFY_TOKEN (nama baru) -> APIFY_API_TOKEN (nama lama)
	if token := os.Getenv("APIFY_TOKEN"); token != "" {
		return token
	}
	if token := os.Getenv("APIFY_API_TOKEN"); token != "" {
		return token
	}
	return ""
}

// parseCORSOrigins parses CORS origins and handles wildcard
func parseCORSOrigins(origins string) []string {
	if origins == "*" {
		return []string{"*"}
	}
	return strings.Split(origins, ",")
}
