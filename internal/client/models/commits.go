package models

import "time"

type Commit struct {
	Commit CommitDetails `json:"commit"`
	Sha    string        `json:"sha"`
	URL    string        `json:"url"`
}

type CommitDetails struct {
	Committer CommitAuthor `json:"committer"`
	Message   string       `json:"message"`
	Tree      CommitTree   `json:"tree"`
	URL       string       `json:"url"`
}

type CommitAuthor struct {
	Date  time.Time `json:"date"`
	Email string    `json:"email"`
	Name  string    `json:"name"`
}

type CommitTree struct {
	Sha string `json:"sha"`
	URL string `json:"url"`
}
