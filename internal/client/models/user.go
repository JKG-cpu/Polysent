package models

import "time"

type Profile struct {
	Login     string `json:"login"`
	Id        int    `json:"id"`
	HtmlURL   string `json:"html_url"`
	AvatarURL string `json:"avatar_url"`

	Name            string `json:"name"`
	Company         string `json:"company"`
	Blog            string `json:"blog"`
	Location        string `json:"location"`
	Email           string `json:"email"`
	Bio             string `json:"bio"`
	TwitterUsername string `json:"twitter_username"`

	PublicRepos int `json:"public_repos"`
	PublicGists int `json:"public_gists"`
	Followers   int `json:"followers"`
	Following   int `json:"following"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CollaboratorUser struct {
	Name       string `json:"login"`
	Id         int    `json:"id"`
	NodeID     string `json:"node_id"`
	AvatarURL  string `json:"avatar_url"`
	GravatarID string `json:"gravatar_id"`
	URL        string `json:"url"`
	HtmlURL    string `json:"html_url"`

	FollowersURL     string `json:"followers_url"`
	FollowingURL     string `json:"following_url"`
	GistsURL         string `json:"gists_url"`
	StarredURL       string `json:"starred_url"`
	SubscriptionsURL string `json:"subscriptions_url"`
	OrganizationsURL string `json:"organizations_url"`

	ReposURL          string `json:"repos_url"`
	EventsURL         string `json:"events_url"`
	ReceivedEventsURL string `json:"received_events_url"`

	Type         string `json:"type"`
	UserViewType string `json:"user_view_type"`

	SiteAdmin   bool                  `json:"site_admin"`
	Permissions RepositoryPermissions `json:"permissions"`
	RoleName    string                `json:"role_name"`
}

type PermissionResponse struct {
	Permission string           `json:"permission"`
	RoleName   string           `json:"role_name"`
	User       CollaboratorUser `json:"user"`
}

type RepositoryPermissions struct {
	Admin    bool `json:"admin"`
	Maintain bool `json:"maintain"`
	Pull     bool `json:"pull"`
	Push     bool `json:"push"`
}
