package models

import "time"

type Release struct {
	URL     string
	HtmlURL string

	Author Profile

	TagName string
	Name    string
	Body    string

	Draft      bool
	PreRelease bool

	CreatedAt   time.Time
	UpdatedAt   time.Time
	PublishedAt time.Time
}
