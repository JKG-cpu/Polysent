package models

import "time"

type Issues struct {
	HtmlURL string

	User   Profile
	Title  string
	State  string
	Body   string
	Number int
	Labels []string

	CreatedAt time.Time
	UpdatedAt time.Time
	ClosedAt  time.Time
	ClosedBy  Profile
}
