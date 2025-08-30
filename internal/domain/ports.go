package domain

import (
	"RSSHub/internal/parser"
	"context"
	"time"
)

type Aggregator interface {
	Start(ctx context.Context) error // Starts background feed polling

	Stop() error // Graceful shutdown

	SetInterval(d time.Duration) // Dynamically changes fetch interval

	Resize(workers int) error // Dynamically resizes worker pool

	AddFeed(feedUrl string)

	ListFeeds()

	DeleteFeed()

	ListArticles()
}

type Repository interface {
	AddFeed(name, url string) error

	ListFeeds() ([]Feed, error)

	DeleteFeed(name string) error

	FetchArticles(feed *parser.RSSFeed) error

	ListFeedArticles(name string) ([]Article, error) 

	Stop() error
}
