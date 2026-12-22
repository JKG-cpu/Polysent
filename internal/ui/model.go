package ui

import tea "charm.land/bubbletea/v2"

type Model struct {
	content string
}

func InitModel() Model {
	return Model{
		"Hello Bubble Tea!!!",
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}
