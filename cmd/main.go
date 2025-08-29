package main

import (
	"RSSHub/adapter/db"
	"RSSHub/adapter/logger"
	"RSSHub/internal/config"
	"log/slog"
)

func main() {
	logger.SetUpLogger()
	config := config.LoadConfig()

	db, err := db.NewPostgresDB(config) // rewrite using interface
	if err != nil {
		slog.Error(err.Error())
	}
	defer db.Close()
}
