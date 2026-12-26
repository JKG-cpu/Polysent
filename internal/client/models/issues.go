package models

import "time"

type Issues struct {
	HtmlURL string `json:"html_url"`

	User        Profile `json:"user"`
	Title       string  `json:"title"`
	State       string  `json:"state"`
	Body        string  `json:"body"`
	Number      int     `json:"number"`
	Labels      []Label `json:"labels"`
	PullRequest *PRs    `json:"pull_request,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ClosedAt  time.Time `json:"closed_at"`
	ClosedBy  Profile   `json:"closed_by"`
}

type Label struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description"`
}
