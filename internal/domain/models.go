package domain

import "time"

type Feed struct {
	Name      string    // Feed name (matches database 'name' field)
	URL       string    // Feed URL (matches database 'url' field)
	CreatedAt time.Time // Creation timestamp (matches database 'created_at' field)
}

type Article struct {
	Title       string
	Link        string
	PublishedAt time.Time
}
