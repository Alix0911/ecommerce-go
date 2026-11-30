// CLI administrateur de la boutique (séparé du CLI client, comme demandé par le sujet).
//
//	go run ./cmd/admin            (API sur http://localhost:8080)
//	API_URL=http://... go run ./cmd/admin
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"shop/internal/apiclient"
	"shop/internal/tui/admin"
)

func main() {
	baseURL := os.Getenv("API_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	p := tea.NewProgram(admin.New(apiclient.New(baseURL)))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(1)
	}
}
