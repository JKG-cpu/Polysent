package models

import "github.com/JKG-cpu/Polysent/internal/client/models"

type GitHubData struct {
	Branches      []models.Branch
	BranchError   error
	BranchMessage string

	Commits       []models.Commit
	CommitError   error
	CommitMessage string

	Issues       []models.Issues
	IssueError   error
	IssueMessage string

	PRs       []models.PRs
	PRError   error
	PRMessage string

	Releases        []models.Release
	ReleasesError   error
	ReleasesMessage string

	Tags       []models.Tag
	TagError   error
	TagMessage string

	Repository        []models.RepositoryInformation
	RepositoryError   error
	RepositoryMessage string

	User        models.CollaboratorUser
	UserError   error
	UserMessage string
}
