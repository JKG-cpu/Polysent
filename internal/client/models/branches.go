package models

type Branch struct {
	Name      string
	Sha       string
	Commit    Commit
	Protected bool
}
