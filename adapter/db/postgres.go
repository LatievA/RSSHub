package db

import (
	"RSSHub/internal/config"
	"RSSHub/internal/domain"
	"database/sql"
	"fmt"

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

func (p *Postgres) AddFeed() {}

func (p *Postgres) ListFeeds() {}

func (p *Postgres) DeleteFeed() {}

func (p *Postgres) FetchArticles() {}

func (p *Postgres) ListFeedArticles() {}

func (p *Postgres) Stop() error {
	return p.db.Close()
}
