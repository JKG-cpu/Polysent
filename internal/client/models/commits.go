package models

import "time"

type Commit struct {
	Commit CommitDetails
	Sha    string
	URL    string
}

type CommitDetails struct {
	Committer CommitAuthor
	Message   string
	Tree      CommitTree
	URL       string
}

type CommitAuthor struct {
	Date  time.Time
	Email string
	Name  string
}

type CommitTree struct {
	Sha string
	URL string
}
