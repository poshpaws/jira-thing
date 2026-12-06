package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// finalModel converts the model returned by tea.Program.Run back to the
// concrete type the caller started the program with.
func finalModel[T tea.Model](m tea.Model) (T, error) {
	t, ok := m.(T)
	if !ok {
		var zero T
		return zero, fmt.Errorf("unexpected TUI model type %T", m)
	}
	return t, nil
}
