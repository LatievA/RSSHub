package main

import (
	"RSSHub/adapter/logger"
	"RSSHub/internal/config"
)

func main() {
	logger.SetUpLogger()
	config := config.LoadConfig()
}
