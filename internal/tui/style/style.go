// Package style regroupe les styles lipgloss partagés par les CLI client et admin.
package style

import "charm.land/lipgloss/v2"

var (
	Title   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")).MarginBottom(1)
	Error   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	Success = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	Help    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)
