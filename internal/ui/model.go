package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/JKG-cpu/Polysent/internal/client"
	"github.com/JKG-cpu/Polysent/internal/data"
	appModels "github.com/JKG-cpu/Polysent/internal/models"
)

type GitHubDataMessage appModels.GitHubData

type Model struct {
	Settings         *data.Settings
	SettingsMissing  bool
	endPointSettings client.EndPointSettings

	FetchCmd    tea.Cmd
	GitHubData  appModels.GitHubData
	Initialized bool
	Loading     bool

	RefreshGitHubData func() tea.Cmd
}

type ProgramInit struct {
	Functions []func()
}

func InitModel(app *appModels.App) Model {
	return Model{
		Settings:         app.Settings,
		SettingsMissing:  !app.Configured,
		endPointSettings: app.EndPointSettings,
	}
}

func (m Model) Init() tea.Cmd {
	if m.SettingsMissing {
		return nil
	}
	return m.FetchCmd
}
