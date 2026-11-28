package core

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DbType  string
	DBurl   string
	BaseUrl string
}

func LoadConfig() *Config {
	_ = godotenv.Load()
	dbPath := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "password"),
		getEnv("DB_NAME", "deribit_db"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_SSL", "disable"),
		getEnv("DB_TIMEZONE", "Asia/Tashkent"),
	)
	return &Config{
		DbType:  getEnv("DB_TYPE", ""),
		DBurl:   dbPath,
		BaseUrl: getEnv("BASE_URL", "https://www.deribit.com/api/v2")}
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
