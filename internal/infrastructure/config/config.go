package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config menyimpan seluruh konfigurasi aplikasi URL Shortener.
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	RateLimit RateLimitConfig
}

type AppConfig struct {
	Name            string
	Port            string
	Environment     string // "development" atau "production"
	BaseURL         string // e.g. "http://localhost:8080"
	ShutdownTimeout time.Duration
}

type DatabaseConfig struct {
	Host               string
	Port               string
	User               string
	Password           string
	Name               string
	SSLMode            string
	MaxOpenConns       int
	MinIdleConns       int
	MaxConnLifetime    time.Duration
	MaxConnIdleTime    time.Duration
	ConnectionTimeout  time.Duration
}

type RedisConfig struct {
	Host         string
	Port         string
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
}

type RateLimitConfig struct {
	Limit  int64         // Jumlah request maksimum
	Window time.Duration // Rentang waktu sliding window (e.g. 1 minute)
}

// LoadConfig memuat konfigurasi dari file .env (jika ada) dan environment variables.
func LoadConfig() (*Config, error) {
	// Muat .env jika file tersedia (tidak error jika tidak ada, misal di docker/prod)
	_ = godotenv.Load()

	cfg := &Config{
		App: AppConfig{
			Name:            getEnv("APP_NAME", "url-shortener"),
			Port:            getEnv("APP_PORT", "8080"),
			Environment:     getEnv("APP_ENV", "development"),
			BaseURL:         getEnv("BASE_URL", "http://localhost:8080"),
			ShutdownTimeout: getEnvAsDuration("SHUTDOWN_TIMEOUT_SECONDS", 10*time.Second),
		},
		Database: DatabaseConfig{
			Host:              getEnv("DB_HOST", "localhost"),
			Port:              getEnv("DB_PORT", "5432"),
			User:              getEnv("DB_USER", "postgres"),
			Password:          getEnv("DB_PASSWORD", "postgres"),
			Name:              getEnv("DB_NAME", "url_shortener_db"),
			SSLMode:           getEnv("DB_SSLMODE", "disable"),
			MaxOpenConns:      getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
			MinIdleConns:      getEnvAsInt("DB_MIN_IDLE_CONNS", 5),
			MaxConnLifetime:   getEnvAsDuration("DB_MAX_CONN_LIFETIME_MINUTES", 30*time.Minute),
			MaxConnIdleTime:   getEnvAsDuration("DB_MAX_CONN_IDLE_MINUTES", 5*time.Minute),
			ConnectionTimeout: getEnvAsDuration("DB_TIMEOUT_SECONDS", 5*time.Second),
		},
		Redis: RedisConfig{
			Host:         getEnv("REDIS_HOST", "localhost"),
			Port:         getEnv("REDIS_PORT", "6379"),
			Password:     getEnv("REDIS_PASSWORD", ""),
			DB:           getEnvAsInt("REDIS_DB", 0),
			PoolSize:     getEnvAsInt("REDIS_POOL_SIZE", 50),
			MinIdleConns: getEnvAsInt("REDIS_MIN_IDLE_CONNS", 10),
		},
		RateLimit: RateLimitConfig{
			Limit:  getEnvAsInt64("RATE_LIMIT_MAX_REQUESTS", 60), // 60 requests
			Window: getEnvAsDuration("RATE_LIMIT_WINDOW_SECONDS", 60*time.Second), // per minute
		},
	}

	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if val, exists := os.LookupEnv(key); exists && val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valStr := getEnv(key, "")
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return defaultVal
}

func getEnvAsInt64(key string, defaultVal int64) int64 {
	valStr := getEnv(key, "")
	if val, err := strconv.ParseInt(valStr, 10, 64); err == nil {
		return val
	}
	return defaultVal
}

func getEnvAsDuration(key string, defaultVal time.Duration) time.Duration {
	valStr := getEnv(key, "")
	if val, err := time.ParseDuration(valStr); err == nil {
		return val
	}
	if seconds, err := strconv.Atoi(valStr); err == nil {
		return time.Duration(seconds) * time.Second
	}
	return defaultVal
}
