package models

type Branch struct {
	Name      string `json:"name"`
	Sha       string `json:"sha"`
	Commit    Commit `json:"commit"`
	Protected bool   `json:"protected"`
}
