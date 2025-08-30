package worker

import (
	"RSSHub/internal/domain"
	"context"
	"fmt"
	"sync"
	"time"
)

// Aggregator implements the domain.Aggregator interface using a worker pool
type Aggregator struct {
	workerPool *WorkerPool
	repository domain.Repository
	ctx        context.Context
	cancel     context.CancelFunc
	mu         sync.RWMutex
}

// NewAggregator creates a new aggregator with the specified configuration
func NewAggregator(workerCount int, interval time.Duration, batchSize int, repo domain.Repository) domain.Aggregator {
	return &Aggregator{
		workerPool: NewWorkerPool(workerCount, interval, batchSize, repo),
		repository: repo,
	}
}

// Start begins the background feed polling
func (a *Aggregator) Start(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	
	// Create a context that we can cancel for shutdown
	a.ctx, a.cancel = context.WithCancel(ctx)
	
	return a.workerPool.Start(a.ctx)
}

// Stop gracefully shuts down the aggregator
func (a *Aggregator) Stop(stop context.CancelFunc, wg *sync.WaitGroup) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	
	// If we have our own cancel function, use it
	if a.cancel != nil {
		a.cancel()
	}
	
	// If an external cancel function is provided, use it too
	if stop != nil {
		stop()
	}
	
	// Stop the worker pool
	err := a.workerPool.Stop()
	
	// If a wait group is provided, mark this task as done
	if wg != nil {
		wg.Done()
	}
	
	return err
}

// SetInterval dynamically changes the fetch interval
func (a *Aggregator) SetInterval(d time.Duration) error {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	return a.workerPool.SetInterval(d)
}

// Resize dynamically resizes the worker pool
func (a *Aggregator) Resize(workers int) error {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	return a.workerPool.Resize(workers)
}

// AddFeed adds a new RSS feed to the database
func (a *Aggregator) AddFeed(name, url string) error {
	return a.repository.AddFeed(name, url)
}

// ListFeeds lists RSS feeds from the database
func (a *Aggregator) ListFeeds(num int) error {
	feeds, err := a.repository.ListFeeds()
	if err != nil {
		return fmt.Errorf("failed to list feeds: %w", err)
	}
	
	if len(feeds) == 0 {
		fmt.Println("No feeds found.")
		return nil
	}
	
	fmt.Println("# Available RSS Feeds")
	fmt.Println()
	
	// Limit the number of feeds displayed
	displayCount := len(feeds)
	if num > 0 && num < len(feeds) {
		displayCount = num
	}
	
	for i := 0; i < displayCount; i++ {
		feed := feeds[i]
		fmt.Printf("%d. Name: %s\n", i+1, feed.Title)
		fmt.Printf("   URL: %s\n", feed.Link)
		fmt.Printf("   Added: %s\n", feed.CreationDate.Format("2006-01-02 15:04"))
		fmt.Println()
	}
	
	return nil
}

// DeleteFeed removes an RSS feed from the database
func (a *Aggregator) DeleteFeed(name string) error {
	return a.repository.DeleteFeed(name)
}

// ListArticles shows the latest articles from a specific feed
func (a *Aggregator) ListArticles(feedName string, num int) error {
	articles, err := a.repository.ListFeedArticles(feedName)
	if err != nil {
		return fmt.Errorf("failed to list articles for feed %s: %w", feedName, err)
	}
	
	if len(articles) == 0 {
		fmt.Printf("No articles found for feed: %s\n", feedName)
		return nil
	}
	
	fmt.Printf("Feed: %s\n", feedName)
	fmt.Println()
	
	// Default to 3 articles if num is not specified or is 0
	displayCount := 3
	if num > 0 {
		displayCount = num
	}
	if displayCount > len(articles) {
		displayCount = len(articles)
	}
	
	for i := 0; i < displayCount; i++ {
		article := articles[i]
		fmt.Printf("%d. [%s] %s\n", i+1, 
			article.PublishedAt.Format("2006-01-02"), 
			article.Title)
		fmt.Printf("   %s\n", article.Link)
		fmt.Println()
	}
	
	return nil
}

// IsRunning returns whether the aggregator is currently running
func (a *Aggregator) IsRunning() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	return a.workerPool.IsRunning()
}
