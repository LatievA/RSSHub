package cmd

import (
	"fmt"
	"log/slog"
	"os"

	"RSSHub/adapter/db"
	"RSSHub/adapter/logger"
	"RSSHub/internal/app"
	"RSSHub/internal/cli"
	"RSSHub/internal/config"
)

func RunApp() {
	// Setup logger
	logger.SetUpLogger()

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	repository, err := db.NewPostgresDB(cfg)
	if err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer repository.Stop()

	// Initialize aggregator with worker system
	aggregator := app.NewAggregator(cfg, repository)

	// Initialize CLI runner
	runner := cli.NewRunner(aggregator)

	// Get command line arguments (skip program name)
	args := os.Args[1:]

	// Run the CLI command
	if err := runner.Run(args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
