package models

type Profile struct {
	Login   string `json:"login"`
	HtmlURL string `json:"html_url"`
}

type RepositoryPermissions struct {
	Admin    bool `json:"admin"`
	Maintain bool `json:"maintain"`
	Pull     bool `json:"pull"`
	Push     bool `json:"push"`
}
