package models

import "time"

type PRs struct {
	HtmlURL string

	Title  string
	User   Profile
	Number int
	State  string

	UpdatedAt time.Time
}
