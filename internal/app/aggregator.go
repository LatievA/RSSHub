package app

import (
	"RSSHub/internal/domain"
	"context"
	"sync"
	"time"
)

type Aggregator struct {
	workers  int
	interval time.Duration
}

func NewAggregator(workers int, interval time.Duration) domain.Aggregator {
	return &Aggregator{workers: workers, interval: interval}
}

func Start(ctx context.Context) error {
	return nil
}

func SetInterval(d time.Duration) error {
	return nil
}

func Resize(workers int) error {
	return nil
}

func AddFeed(name, url string) error {
	return nil
}

func ListFeeds(num int) error {
	return nil
}

func DeleteFeed(name string) error {
	return nil
}

func ListArticles(feedName string, num int) error {
	return nil
}

func stop(stop context.CancelFunc, wg *sync.WaitGroup) error {
	return nil
}
