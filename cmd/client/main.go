// CLI client de la boutique.
//
//	go run ./cmd/client            (API sur http://localhost:8080)
//	API_URL=http://... go run ./cmd/client
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"shop/internal/apiclient"
	"shop/internal/tui/client"
)

func main() {
	baseURL := os.Getenv("API_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	api := apiclient.New(baseURL)

	p := tea.NewProgram(client.NewLoginModel(api))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(1)
	}
}
