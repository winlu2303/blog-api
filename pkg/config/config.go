package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	// База данных
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// JWT
	JWTSecret []byte
	JWTExpiry time.Duration

	// Сервер
	ServerPort string
	LogLevel   string
}

// Load загружает конфигурацию из .env файла и переменных окружения
func Load() *Config {

	if err := godotenv.Load(); err != nil {
		log.Println("Внимание: .env файл не найден, используем переменные окружения")
	}

	// JWT срок действия
	expiryHours, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))

	return &Config{
		// База данных
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "blog_db"),

		// JWT
		JWTSecret: []byte(getEnv("JWT_SECRET", "default-secret-key-please-change")),
		JWTExpiry: time.Duration(expiryHours) * time.Hour,

		// Сервер
		ServerPort: getEnv("SERVER_PORT", "8080"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
	}
}

// getEnv возвращает значение переменной окружения
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetDBConnectionString возвращает строку подключения к PostgreSQL
func (c *Config) GetDBConnectionString() string {
	return "host=" + c.DBHost +
		" port=" + c.DBPort +
		" user=" + c.DBUser +
		" password=" + c.DBPassword +
		" dbname=" + c.DBName +
		" sslmode=disable"
}
