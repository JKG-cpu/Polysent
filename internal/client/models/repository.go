package models

import "time"

type RepositoryInformation struct {
	Owner    RepositoryOwner `json:"owner"`
	FullName string          `json:"full_name"`
	Name     string          `json:"name"`
	HtmlURL  string          `json:"html_url"`

	Description   string     `json:"description"`
	Language      string     `json:"language"`
	DefaultBranch string     `json:"default_branch"`
	Visibility    Visibility `json:"visibility"`

	Permissions RepositoryPermissions `json:"permissions"`
	License     RepositoryLicense     `json:"license"`
	ReadMe      RepositoryReadMe      `json:"read_me"`

	Size int `json:"size"`

	StarGazersCount int    `json:"stargazers_count"`
	Forks           int    `json:"forks"`
	Watchers        int    `json:"watchers"`
	Homepage        string `json:"homepage"`

	Archived bool `json:"archived"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	PushedAt  time.Time `json:"pushed_at"`
}

type Visibility string

const (
	PRIVATE  Visibility = "private"
	PUBLIC   Visibility = "public"
	INTERNAL Visibility = "internal"
)

type RepositoryOwner struct {
	Login      string `json:"login"`
	Id         int    `json:"id"`
	ProfileURL string `json:"html_url"`
	Type       string `json:"type"`
}

type RepositoryReadMe struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type RepositoryContent struct {
	Name    string              `json:"name"`
	Path    string              `json:"path"`
	Size    int                 `json:"size"`
	Type    string              `json:"type"`
	Content []RepositoryContent `json:"content"`
}

type RepositoryLicense struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	URL  string `json:"url"`
}
