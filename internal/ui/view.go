package ui

import tea "charm.land/bubbletea/v2"

func (m Model) View() tea.View {
	view := tea.NewView(m.content)
	view.AltScreen = true

	return view
}
