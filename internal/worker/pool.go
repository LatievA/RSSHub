package worker

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"RSSHub/internal/domain"
	"RSSHub/internal/parser"
)

// FeedJob represents a RSS feed to be processed
type FeedJob struct {
	Name string
	URL  string
}

// WorkerPool manages concurrent RSS feed processing
type WorkerPool struct {
	// Configuration
	workerCount  int32 // Use atomic for thread-safe access
	tickInterval int64 // Use atomic for thread-safe access (nanoseconds)
	batchSize    int

	// Dependencies
	repository domain.Repository
	logger     *log.Logger

	// Channel and synchronization
	jobsChan      chan FeedJob
	quit          chan struct{}
	tickerRefresh chan struct{}
	workerWG      sync.WaitGroup
	tickerMutex   sync.RWMutex
	ticker        *time.Ticker

	// State management
	isRunning    int32 // Use atomic for thread-safe access
	workersMu    sync.RWMutex
	workers      []context.CancelFunc
	shuttingDown int32 // Use atomic to indicate shutdown state
}

// NewWorkerPool creates a new worker pool with the specified configuration
func NewWorkerPool(workerCount int, interval time.Duration, batchSize int, repo domain.Repository) *WorkerPool {
	return &WorkerPool{
		workerCount:   int32(workerCount),
		tickInterval:  int64(interval),
		batchSize:     batchSize,
		repository:    repo,
		logger:        log.New(os.Stdout, "[WORKER] ", log.LstdFlags),
		jobsChan:      make(chan FeedJob, batchSize*2), // Buffer to prevent blocking
		quit:          make(chan struct{}),
		tickerRefresh: make(chan struct{}, 1), // Buffered channel for ticker refresh
		workers:       make([]context.CancelFunc, 0, workerCount),
	}
}

// Start begins the worker pool and ticker
func (wp *WorkerPool) Start(ctx context.Context) error {
	// Check if already running using atomic operation
	if !atomic.CompareAndSwapInt32(&wp.isRunning, 0, 1) {
		wp.logger.Println("Background process is already running")
		return nil
	}

	// Start workers
	if err := wp.startWorkers(ctx); err != nil {
		atomic.StoreInt32(&wp.isRunning, 0)
		return fmt.Errorf("failed to start workers: %w", err)
	}

	// Start ticker
	if err := wp.startTicker(ctx); err != nil {
		wp.stopWorkers()
		atomic.StoreInt32(&wp.isRunning, 0)
		return fmt.Errorf("failed to start ticker: %w", err)
	}

	workerCount := atomic.LoadInt32(&wp.workerCount)
	interval := time.Duration(atomic.LoadInt64(&wp.tickInterval))
	wp.logger.Printf("The background process for fetching feeds has started (interval = %v, workers = %d)",
		interval, workerCount)

	return nil
}

// Stop gracefully shuts down the worker pool
func (wp *WorkerPool) Stop() error {
	// Check if not running
	if !atomic.CompareAndSwapInt32(&wp.isRunning, 1, 0) {
		return nil
	}

	// Stop ticker first
	wp.stopTicker()

	// Signal quit to all goroutines
	close(wp.quit)

	// Stop workers
	wp.stopWorkers()

	// Wait for all workers to finish
	wp.workerWG.Wait()

	// Close jobs channel safely after all workers are done
	go func() {
		// Drain any remaining jobs before closing
		for {
			select {
			case <-wp.jobsChan:
				// Continue draining
			default:
				close(wp.jobsChan)
				return
			}
		}
	}()

	wp.logger.Println("Graceful shutdown: aggregator stopped")
	return nil
}

// SetInterval dynamically changes the fetch interval
func (wp *WorkerPool) SetInterval(newInterval time.Duration) error {
	if !wp.IsRunning() {
		return fmt.Errorf("aggregator is not running")
	}

	oldInterval := time.Duration(atomic.LoadInt64(&wp.tickInterval))
	atomic.StoreInt64(&wp.tickInterval, int64(newInterval))

	// Restart ticker with new interval
	wp.tickerMutex.Lock()
	if wp.ticker != nil {
		wp.ticker.Stop()
		wp.ticker = time.NewTicker(newInterval)
	}
	wp.tickerMutex.Unlock()

	// Signal ticker routine to refresh
	select {
	case wp.tickerRefresh <- struct{}{}:
	default:
		// Channel full, skip (refresh is already pending)
	}

	wp.logger.Printf("Interval of fetching feeds changed from %v to %v", oldInterval, newInterval)
	return nil
}

// Resize dynamically resizes the worker pool
func (wp *WorkerPool) Resize(newWorkerCount int) error {
	if !wp.IsRunning() {
		return fmt.Errorf("aggregator is not running")
	}

	oldWorkerCount := atomic.LoadInt32(&wp.workerCount)
	atomic.StoreInt32(&wp.workerCount, int32(newWorkerCount))

	wp.workersMu.Lock()
	defer wp.workersMu.Unlock()

	currentWorkers := len(wp.workers)

	if newWorkerCount > currentWorkers {
		// Add new workers
		for i := currentWorkers; i < newWorkerCount; i++ {
			ctx, cancel := context.WithCancel(context.Background())
			wp.workers = append(wp.workers, cancel)
			wp.workerWG.Add(1)
			go wp.worker(ctx, i)
		}
	} else if newWorkerCount < currentWorkers {
		// Remove excess workers
		for i := newWorkerCount; i < currentWorkers; i++ {
			if i < len(wp.workers) {
				wp.workers[i]() // Cancel the context
			}
		}
		wp.workers = wp.workers[:newWorkerCount]
	}

	wp.logger.Printf("Number of workers changed from %d to %d", oldWorkerCount, newWorkerCount)
	return nil
}

// IsRunning returns whether the worker pool is currently running
func (wp *WorkerPool) IsRunning() bool {
	return atomic.LoadInt32(&wp.isRunning) == 1
}

// startWorkers starts the specified number of worker goroutines
func (wp *WorkerPool) startWorkers(ctx context.Context) error {
	wp.workersMu.Lock()
	defer wp.workersMu.Unlock()

	workerCount := int(atomic.LoadInt32(&wp.workerCount))
	wp.workers = make([]context.CancelFunc, 0, workerCount)

	for i := 0; i < workerCount; i++ {
		workerCtx, cancel := context.WithCancel(ctx)
		wp.workers = append(wp.workers, cancel)
		wp.workerWG.Add(1)
		go wp.worker(workerCtx, i)
	}

	return nil
}

// stopWorkers cancels all worker contexts
func (wp *WorkerPool) stopWorkers() {
	wp.workersMu.Lock()
	defer wp.workersMu.Unlock()

	for _, cancel := range wp.workers {
		cancel()
	}
	wp.workers = nil
}

// startTicker starts the ticker that schedules feed fetching
func (wp *WorkerPool) startTicker(ctx context.Context) error {
	interval := time.Duration(atomic.LoadInt64(&wp.tickInterval))

	wp.tickerMutex.Lock()
	wp.ticker = time.NewTicker(interval)
	wp.tickerMutex.Unlock()

	wp.workerWG.Add(1)
	go wp.tickerRoutine(ctx)

	return nil
}

// stopTicker safely stops the ticker
func (wp *WorkerPool) stopTicker() {
	wp.tickerMutex.Lock()
	defer wp.tickerMutex.Unlock()

	if wp.ticker != nil {
		wp.ticker.Stop()
		wp.ticker = nil
	}
}

// tickerRoutine runs the ticker that periodically fetches feeds
func (wp *WorkerPool) tickerRoutine(ctx context.Context) {
	defer wp.workerWG.Done()

	// Initial tick to start processing immediately
	wp.fetchFeedsFromDB()

	for {
		// Get current ticker safely
		wp.tickerMutex.RLock()
		currentTicker := wp.ticker
		wp.tickerMutex.RUnlock()

		if currentTicker != nil {
			select {
			case <-ctx.Done():
				return
			case <-wp.quit:
				return
			case <-currentTicker.C:
				wp.fetchFeedsFromDB()
			case <-wp.tickerRefresh:
				// Ticker was refreshed, continue loop to get new ticker
				continue
			}
		} else {
			// If no ticker, wait a bit before checking again
			select {
			case <-ctx.Done():
				return
			case <-wp.quit:
				return
			case <-wp.tickerRefresh:
				// Ticker was refreshed, continue loop to get new ticker
				continue
			case <-time.After(100 * time.Millisecond):
				// Continue loop to check for ticker again
			}
		}
	}
}

// fetchFeedsFromDB retrieves feeds from the database and sends them to workers
func (wp *WorkerPool) fetchFeedsFromDB() {
	// Get prioritized feeds (oldest first or never updated)
	feeds, err := wp.repository.GetPrioritizedFeeds(wp.batchSize)
	if err != nil {
		wp.logger.Printf("Error fetching feeds from database: %v", err)
		return
	}

	if len(feeds) == 0 {
		wp.logger.Println("No feeds found in database")
		return
	}

	wp.logger.Printf("Fetching %d prioritized feeds", len(feeds))

	// Send jobs to workers (non-blocking with timeout)
	for _, feed := range feeds {
		job := FeedJob{
			Name: feed.Name, // Using Name from domain.Feed
			URL:  feed.URL,  // Using URL from domain.Feed
		}

		select {
		case wp.jobsChan <- job:
			// Job sent successfully
		case <-time.After(1 * time.Second):
			wp.logger.Printf("Warning: Job queue full, skipping feed: %s", job.Name)
		}
	}
}

// worker processes RSS feed jobs
func (wp *WorkerPool) worker(ctx context.Context, workerID int) {
	defer wp.workerWG.Done()

	wp.logger.Printf("Worker %d started", workerID)
	defer wp.logger.Printf("Worker %d stopped", workerID)

	for {
		select {
		case <-ctx.Done():
			return
		case <-wp.quit:
			return
		case job, ok := <-wp.jobsChan:
			if !ok {
				return // Channel closed
			}
			wp.processJob(job, workerID)
		}
	}
}

// processJob processes a single RSS feed job
func (wp *WorkerPool) processJob(job FeedJob, workerID int) {
	wp.logger.Printf("Worker %d processing feed: %s (%s)", workerID, job.Name, job.URL)

	// Parse RSS feed
	feed, err := parser.ParseRSS(job.URL)
	if err != nil {
		wp.logger.Printf("Worker %d error parsing RSS feed %s: %v", workerID, job.Name, err)
		// Update timestamp even on error to avoid repeatedly trying broken feeds
		if updateErr := wp.repository.UpdateFeedTimestamp(job.Name); updateErr != nil {
			wp.logger.Printf("Worker %d error updating feed timestamp %s: %v", workerID, job.Name, updateErr)
		}
		return
	}

	if len(feed.Channel.Item) == 0 {
		wp.logger.Printf("Worker %d: No articles found in feed %s", workerID, job.Name)
		// Still update timestamp as we successfully fetched (empty feed)
		if err := wp.repository.UpdateFeedTimestamp(job.Name); err != nil {
			wp.logger.Printf("Worker %d error updating feed timestamp %s: %v", workerID, job.Name, err)
		}
		return
	}

	// Store articles in database
	if err := wp.repository.FetchArticles(feed, job.Name); err != nil {
		wp.logger.Printf("Worker %d error storing articles for feed %s: %v", workerID, job.Name, err)
		return
	}

	// Update the feed's timestamp
	if err := wp.repository.UpdateFeedTimestamp(job.Name); err != nil {
		wp.logger.Printf("Worker %d error updating feed timestamp %s: %v", workerID, job.Name, err)
	}

	wp.logger.Printf("Worker %d successfully processed %d articles from feed %s",
		workerID, len(feed.Channel.Item), job.Name)
}
