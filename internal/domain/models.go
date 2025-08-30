package domain

import "time"

type Feed struct {
	Title        string
	Link         string
	CreationDate time.Time
}

type Article struct {
	Title string
	Link string
	PublishedAt time.Time
}
