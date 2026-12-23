package models

import "time"

type RepositoryInformation struct {
	Owner    RepositoryOwner
	FullName string
	Name     string
	HtmlURL  string

	Description   string
	Language      string
	DefaultBranch string
	Visibility    Visibility

	Permissions RepositoryPermissions
	ReadMe      RepositoryReadMe

	Size int

	StarGazersCount int
	Forks           int
	Watchers        int
	Homepage        string

	Archived bool

	CreatedAt time.Time
	UpdatedAt time.Time
	PushedAt  time.Time
}

type Visibility int

const (
	PRIVATE Visibility = iota
	PUBLIC
	INTERNAL
)

type RepositoryOwner struct {
	Login      string
	Id         int
	ProfileURL string
	Type       string
}

type RepositoryReadMe struct {
	Name    string
	Content string
}

type RepositoryContent struct {
	Name    string
	Path    string
	Size    int
	Type    string
	content []RepositoryContent
}

type RepositoryLicense struct {
	Key  string
	Name string
	URL  string
}
