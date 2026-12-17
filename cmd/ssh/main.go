// Serveur SSH : donne accès aux deux interfaces sans installer les CLI.
//
//	ssh -p 2222 localhost   (client)
//	ssh -p 2223 localhost   (admin)
package main

import (
	"log"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/bubbletea"

	"shop/internal/apiclient"
	"shop/internal/tui/admin"
	"shop/internal/tui/client"
)

func main() {
	apiURL := envOr("API_URL", "http://localhost:8080")
	keyPath := envOr("SSH_HOST_KEY", "ssh_host_key") 

	clientServer := newServer(":"+envOr("SSH_CLIENT_PORT", "2222"), keyPath, func() tea.Model {
		return client.New(apiclient.New(apiURL))
	})
	adminServer := newServer(":"+envOr("SSH_ADMIN_PORT", "2223"), keyPath, func() tea.Model {
		return admin.New(apiclient.New(apiURL))
	})

	go func() { log.Fatal(clientServer.ListenAndServe()) }()
	log.Printf("SSH client sur %s, SSH admin sur %s", clientServer.Addr, adminServer.Addr)
	log.Fatal(adminServer.ListenAndServe())
}

func newServer(addr, keyPath string, newApp func() tea.Model) *ssh.Server {
	s, err := wish.NewServer(
		wish.WithAddress(addr),
		wish.WithHostKeyPath(keyPath),
		wish.WithMiddleware(
			bubbletea.Middleware(func(ssh.Session) (tea.Model, []tea.ProgramOption) {
				return newApp(), nil
			}),
			activeterm.Middleware(),
		),
	)
	if err != nil {
		log.Fatal(err)
	}
	return s
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}