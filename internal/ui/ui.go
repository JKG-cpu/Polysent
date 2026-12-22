package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

func Run() {
	program := tea.NewProgram(InitModel())

	if _, err := program.Run(); err != nil {
		fmt.Printf("There was an error when initializing the UI: %s", err)
	}
}
