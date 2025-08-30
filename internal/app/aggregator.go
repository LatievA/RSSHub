package app

import (
	"RSSHub/internal/config"
	"RSSHub/internal/domain"
	"RSSHub/internal/worker"
)

// NewAggregator creates a new aggregator using the worker implementation
func NewAggregator(cfg *config.Config, repo domain.Repository) domain.Aggregator {
	return worker.NewAggregator(
		cfg.Workers,
		cfg.Interval,
		cfg.FetchBatchSize,
		repo,
	)
}
