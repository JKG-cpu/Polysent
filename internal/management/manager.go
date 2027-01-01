// Package management
// This will be managing all of the technical communications that have to happened
// between each package.
// It is meant to be called via Run().
package management

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/JKG-cpu/Polysent/internal/client"
	"github.com/JKG-cpu/Polysent/internal/data"
	"github.com/JKG-cpu/Polysent/internal/models"
	"github.com/JKG-cpu/Polysent/internal/ui"
)

func Run() {
	app, err := NewApp()

	if err != nil {
		fmt.Printf("fatal error: %v\n", err)
		os.Exit(1)
		return
	}

	model := ui.InitModel(app)
	model.FetchCmd = fetchGitHubCmd(app.EndPointSettings)
	model.RefreshGitHubData = func() tea.Cmd { return fetchGitHubCmd(app.EndPointSettings) }
	program := tea.NewProgram(model)

	if _, err := program.Run(); err != nil {
		fmt.Printf("Error running the Bubble Tea Program: %v\n", err)
		return
	}
}

func NewApp() (*models.App, error) {
	tokenStore, err := data.NewTokenStore()
	if err != nil {
		return nil, fmt.Errorf("error when getting token store: %w", err)
	}

	settings, err := data.LoadSettings()
	if err != nil {
		return nil, fmt.Errorf("error when getting settings: %w", err)
	}

	app := &models.App{
		TokenStore: tokenStore,
		Settings:   settings,
		Configured: settings.IsSet(),
	}

	if app.Configured {
		app.EndPointSettings = client.Initialize(app.Settings.RepositoryOwner, app.Settings.Repository, app.TokenStore, app.Settings.User)
	}

	return app, nil
}

func fetchGitHubCmd(eps client.EndPointSettings) tea.Cmd {
	return func() tea.Msg {
		gitHubData := FetchGitHubData(eps)
		return ui.GitHubDataMessage(gitHubData)
	}
}
