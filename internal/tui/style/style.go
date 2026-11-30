// Package style regroupe les styles lipgloss partagés par les CLI client et admin.
package style

import "charm.land/lipgloss/v2"

var (
	Title   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")).MarginBottom(1)
	Error   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	Success = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	Help    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

// Header affiche le titre et l'email de l'utilisateur sur la même ligne.
// On retire la marge du bas de Title : sinon Render produit 2 lignes
// et tout ce qui est ajouté après (l'email) passe à la ligne suivante.
func Header(title, email string) string {
	return Title.UnsetMarginBottom().Render(title) + "  " + Help.Render(email) + "\n\n"
}
