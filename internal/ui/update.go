package ui

import (
	tea "charm.land/bubbletea/v2"
	appModels "github.com/JKG-cpu/Polysent/internal/models"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case GitHubDataMessage:
		m.GitHubData = appModels.GitHubData(msg)
		m.Initialized = true
		m.Loading = true
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}
