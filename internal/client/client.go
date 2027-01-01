package client

import (
	models "github.com/JKG-cpu/Polysent/internal/client/models"
)

type ModelType int

const (
	BRANCH ModelType = iota
	COMMIT
	ISSUES
	PRS
	RELEASES
	REPOSITORY
	TAGS
	USER
)

func GetBranches(endPointSettings EndPointSettings) ([]models.Branch, error) {
	return GetResponse[models.Branch](endPointSettings, BRANCH)
}

func GetCommits(endPointSettings EndPointSettings) ([]models.Commit, error) {
	return GetResponse[models.Commit](endPointSettings, COMMIT)
}

func GetIssues(endPointSettings EndPointSettings) ([]models.Issues, error) {
	var fetchedIssues []models.Issues
	var issues []models.Issues
	var err error

	fetchedIssues, err = GetResponse[models.Issues](endPointSettings, ISSUES)

	if err != nil {
		return fetchedIssues, err
	}

	// Filter out ISSUES (PRs are included in GET)
	for _, issue := range fetchedIssues {
		if issue.PullRequest == nil {
			issues = append(issues, issue)
		}
	}

	return issues, err
}

func GetPRS(endPointSettings EndPointSettings) ([]models.PRs, error) {
	return GetResponse[models.PRs](endPointSettings, PRS)
}

func GetReleases(endPointSettings EndPointSettings) ([]models.Release, error) {
	return GetResponse[models.Release](endPointSettings, RELEASES)
}

func GetRepository(endPointSettings EndPointSettings) ([]models.RepositoryInformation, error) {
	return GetResponse[models.RepositoryInformation](endPointSettings, REPOSITORY)
}

func GetTags(endPointSettings EndPointSettings) ([]models.Tag, error) {
	return GetResponse[models.Tag](endPointSettings, TAGS)
}

func GetUserInfo(endPointSettings EndPointSettings) (models.CollaboratorUser, error) {
	return GetSingleResponse[models.CollaboratorUser](endPointSettings, USER)
}
