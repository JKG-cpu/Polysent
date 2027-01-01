package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

func (m Model) View() tea.View {
	content := fmt.Sprintf("Settings Missing?: %t\nInitialized Program?: %t\nLoading?: %t\n", m.SettingsMissing, m.Initialized, m.Loading)

	view := tea.NewView(content)
	view.AltScreen = true

	return view
}
