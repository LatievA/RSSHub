package db

import (
	"RSSHub/internal/config"
	"RSSHub/internal/domain"
	"RSSHub/internal/parser"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type Postgres struct {
	db *sql.DB
}

func NewPostgresDB(config *config.Config) (domain.Repository, error) { // rewrite using interface
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect db: %w", err)
	}

	return &Postgres{db: db}, nil
}

func (p *Postgres) AddFeed(name, url string) error {
	query := `
		INSERT INTO feeds (name, url, created_at, updated_at)
		VALUES ($1, $2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (name) DO NOTHING
	`
	
	_, err := p.db.Exec(query, name, url)
	if err != nil {
		return fmt.Errorf("failed to insert feed: %w", err)
	}
	
	return nil
}

func (p *Postgres) ListFeeds() ([]domain.Feed, error) {
	query := `SELECT name, url, created_at FROM feeds ORDER BY created_at DESC`
	
	rows, err := p.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query feeds: %w", err)
	}
	defer rows.Close()
	
	var feeds []domain.Feed
	for rows.Next() {
		var feed domain.Feed
		if err := rows.Scan(&feed.Name, &feed.URL, &feed.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan feed row: %w", err)
		}
		feeds = append(feeds, feed)
	}
	
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating feed rows: %w", err)
	}
	
	return feeds, nil
}

// GetPrioritizedFeeds returns feeds ordered by last update time (oldest first)
func (p *Postgres) GetPrioritizedFeeds(limit int) ([]domain.Feed, error) {
	query := `
		SELECT name, url, created_at 
		FROM feeds 
		ORDER BY updated_at ASC, created_at ASC
		LIMIT $1
	`
	
	rows, err := p.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query prioritized feeds: %w", err)
	}
	defer rows.Close()
	
	var feeds []domain.Feed
	for rows.Next() {
		var feed domain.Feed
		if err := rows.Scan(&feed.Name, &feed.URL, &feed.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan feed row: %w", err)
		}
		feeds = append(feeds, feed)
	}
	
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating feed rows: %w", err)
	}
	
	return feeds, nil
}

func (p *Postgres) DeleteFeed(name string) error {
	// First delete associated articles (due to foreign key constraint)
	deleteArticlesQuery := `
		DELETE FROM articles 
		WHERE feed_id IN (
			SELECT id FROM feeds WHERE name = $1
		)
	`
	
	_, err := p.db.Exec(deleteArticlesQuery, name)
	if err != nil {
		return fmt.Errorf("failed to delete articles for feed: %w", err)
	}
	
	// Then delete the feed
	deleteFeedQuery := `DELETE FROM feeds WHERE name = $1`
	
	result, err := p.db.Exec(deleteFeedQuery, name)
	if err != nil {
		return fmt.Errorf("failed to delete feed: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("feed not found: %s", name)
	}
	
	return nil
}

func (p *Postgres) FetchArticles(feed *parser.RSSFeed, feedName string) error {
	// First, get the feed ID
	var feedID int
	getFeedIDQuery := `SELECT id FROM feeds WHERE name = $1`
	err := p.db.QueryRow(getFeedIDQuery, feedName).Scan(&feedID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("feed not found: %s", feedName)
		}
		return fmt.Errorf("failed to get feed ID: %w", err)
	}
	
	// Insert articles for this feed with deduplication
	insertArticleQuery := `
		INSERT INTO articles (title, link, description, published_at, feed_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (link, feed_id) DO NOTHING
	`
	
	for _, item := range feed.Channel.Item {
		// Parse the pub date - RSS typically uses RFC1123 format
		var publishedAt time.Time
		if item.PubDate != "" {
			// Try common RSS date formats
			formats := []string{
				time.RFC1123Z, // "Mon, 02 Jan 2006 15:04:05 -0700"
				time.RFC1123,  // "Mon, 02 Jan 2006 15:04:05 MST"
				time.RFC822Z,  // "02 Jan 06 15:04 -0700"
				time.RFC822,   // "02 Jan 06 15:04 MST"
			}
			
			for _, format := range formats {
				if parsedTime, err := time.Parse(format, item.PubDate); err == nil {
					publishedAt = parsedTime
					break
				}
			}
			
			// If parsing failed, use current time
			if publishedAt.IsZero() {
				publishedAt = time.Now()
			}
		} else {
			publishedAt = time.Now()
		}
		
		_, err := p.db.Exec(insertArticleQuery, item.Title, item.Link, item.Description, publishedAt, feedID)
		if err != nil {
			return fmt.Errorf("failed to insert article '%s': %w", item.Title, err)
		}
	}
	
	return nil
}

func (p *Postgres) ListFeedArticles(name string) ([]domain.Article, error) {
	query := `
		SELECT a.title, a.link, a.published_at
		FROM articles a
		INNER JOIN feeds f ON a.feed_id = f.id
		WHERE f.name = $1
		ORDER BY a.published_at DESC
	`
	
	rows, err := p.db.Query(query, name)
	if err != nil {
		return nil, fmt.Errorf("failed to query articles: %w", err)
	}
	defer rows.Close()
	
	var articles []domain.Article
	for rows.Next() {
		var article domain.Article
		if err := rows.Scan(&article.Title, &article.Link, &article.PublishedAt); err != nil {
			return nil, fmt.Errorf("failed to scan article row: %w", err)
		}
		articles = append(articles, article)
	}
	
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating article rows: %w", err)
	}
	
	return articles, nil
}

// UpdateFeedTimestamp updates the updated_at timestamp for a feed
func (p *Postgres) UpdateFeedTimestamp(name string) error {
	query := `UPDATE feeds SET updated_at = CURRENT_TIMESTAMP WHERE name = $1`
	
	_, err := p.db.Exec(query, name)
	if err != nil {
		return fmt.Errorf("failed to update feed timestamp: %w", err)
	}
	
	return nil
}

func (p *Postgres) Stop() error {
	return p.db.Close()
}
