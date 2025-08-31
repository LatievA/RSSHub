package domain

import (
	"context"
	"sync"
	"time"

	"RSSHub/internal/parser"
)

type Aggregator interface {
	Start(ctx context.Context) error // Starts background feed polling

	SetInterval(d time.Duration) error // Dynamically changes fetch interval

	Resize(workers int) error // Dynamically resizes worker pool

	AddFeed(name, url string) error

	ListFeeds(num int) error

	DeleteFeed(name string) error

	ListArticles(feedName string, num int) error

	Stop(stop context.CancelFunc, wg *sync.WaitGroup) error // Graceful shutdown
}

type Repository interface {
	AddFeed(name, url string) error

	ListFeeds() ([]Feed, error)

	GetPrioritizedFeeds(limit int) ([]Feed, error)

	DeleteFeed(name string) error

	FetchArticles(feed *parser.RSSFeed, feedName string) error

	ListFeedArticles(name string) ([]Article, error)

	UpdateFeedTimestamp(name string) error

	Stop() error
}
