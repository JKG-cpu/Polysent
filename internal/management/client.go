package management

import (
	"sync"

	"github.com/JKG-cpu/Polysent/internal/client"
	appModels "github.com/JKG-cpu/Polysent/internal/models"
)

func FetchGitHubData(eps client.EndPointSettings) appModels.GitHubData {
	var result appModels.GitHubData
	var wg sync.WaitGroup

	wg.Add(8)
	go func() {
		defer wg.Done()

		result.Branches, result.BranchError = client.GetBranches(eps)
		if result.BranchError != nil {
			result.BranchMessage = result.BranchError.Error()
		}
	}()

	go func() {
		defer wg.Done()

		result.Commits, result.CommitError = client.GetCommits(eps)
		if result.CommitError != nil {
			result.CommitMessage = result.CommitError.Error()
		}
	}()

	go func() {
		defer wg.Done()

		result.Issues, result.IssueError = client.GetIssues(eps)
		if result.IssueError != nil {
			result.IssueMessage = result.IssueError.Error()
		}
	}()

	go func() {
		defer wg.Done()

		result.PRs, result.PRError = client.GetPRS(eps)
		if result.PRError != nil {
			result.PRMessage = result.PRError.Error()
		}
	}()

	go func() {
		defer wg.Done()

		result.Releases, result.ReleasesError = client.GetReleases(eps)
		if result.ReleasesError != nil {
			result.ReleasesMessage = result.ReleasesError.Error()
		}
	}()

	go func() {
		defer wg.Done()

		result.Tags, result.TagError = client.GetTags(eps)
		if result.TagError != nil {
			result.TagMessage = result.TagError.Error()
		}
	}()

	go func() {
		defer wg.Done()

		result.Repository, result.RepositoryError = client.GetRepository(eps)
		if result.RepositoryError != nil {
			result.RepositoryMessage = result.RepositoryError.Error()
		}
	}()

	go func() {
		defer wg.Done()

		result.User, result.UserError = client.GetUserInfo(eps)
		if result.UserError != nil {
			result.UserMessage = result.UserError.Error()
		}
	}()

	return result
}
