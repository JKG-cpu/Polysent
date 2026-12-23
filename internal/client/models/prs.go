package models

import "time"

type PRs struct {
	HtmlURL string `json:"html_url"`

	Title  string  `json:"title"`
	User   Profile `json:"user"`
	Number int     `json:"number"`
	State  string  `json:"state"`

	UpdatedAt time.Time `json:"updated_at"`
}
