package main

import (
	"RSSHub/adapter/db"
	"RSSHub/adapter/logger"
	"RSSHub/internal/config"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.SetUpLogger()
	config := config.LoadConfig()

	db, err := db.NewPostgresDB(config) // rewrite using interface
	if err != nil {
		slog.Error(err.Error())
	}
	defer db.Stop()
}
