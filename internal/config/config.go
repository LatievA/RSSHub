package config

import (
	"log"
	"os"
	"time"
	"strconv"
)

type Config struct {
	Interval       time.Duration
	Workers        int
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	LogLevel       string
	FetchBatchSize int
}

func LoadConfig() *Config {
	intervalStr := getEnv("CLI_APP_TIMER_INTERVAL", "3m")
	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		log.Fatalf("invalid CLI_APP_TIMER_INTERVAL: %v", err)
	}

	workers, err := strconv.Atoi(getEnv("CLI_APP_WORKERS_COUNT", "3"))
	if err != nil {
		log.Fatalf("invalid CLI_APP_WORKERS_COUNT: %v", err)
	}

	batchSize, err := strconv.Atoi(getEnv("FETCH_BATCH_SIZE", "10"))
	if err != nil {
		log.Fatalf("invalid FETCH_BATCH_SIZE: %v", err)
	}

	return &Config{
		Interval:       interval,
		Workers:        workers,
		DBHost:         getEnv("POSTGRES_HOST", "localhost"),
		DBPort:         getEnv("POSTGRES_PORT", "5432"),
		DBUser:         getEnv("POSTGRES_USER", "postgres"),
		DBPassword:     getEnv("POSTGRES_PASSWORD", "changeme"),
		DBName:         getEnv("POSTGRES_DBNAME", "rsshub"),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		FetchBatchSize: batchSize,
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
