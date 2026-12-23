package models

import "time"

type Release struct {
	URL     string `json:"url"`
	HtmlURL string `json:"html_url"`

	Author Profile `json:"author"`

	TagName string `json:"tag_name"`
	Name    string `json:"name"`
	Body    string `json:"body"`

	Draft      bool `json:"draft"`
	PreRelease bool `json:"prerelease"`

	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	PublishedAt time.Time `json:"published_at"`
}
