package models

type Profile struct {
	Login   string
	HtmlURL string
}

type RepositoryPermissions struct {
	Admin    bool
	maintain bool
	pull     bool
	push     bool
}
