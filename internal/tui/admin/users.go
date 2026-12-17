package admin

import (
	"fmt"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/style"
)

type usersLoadedMsg struct{ users []models.User }
type usersErrorMsg struct{ err error }
type userDoneMsg struct{ info string }

func loadUsersCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		users, err := api.ListUsers()
		if err != nil {
			return usersErrorMsg{err}
		}
		return usersLoadedMsg{users}
	}
}

func userActionCmd(info string, op func() error) tea.Cmd {
	return func() tea.Msg {
		if err := op(); err != nil {
			return usersErrorMsg{err}
		}
		return userDoneMsg{info}
	}
} 

type usersModel struct {
	api      *apiclient.Client
	table    table.Model
	users    []models.User
	loading  bool
	deleting bool 
	err      string
}

func newUsers(api *apiclient.Client) (usersModel, tea.Cmd) {
	columns := []table.Column{
		{Title: "Email", Width: 34},
		{Title: "Rôle", Width: 8},
		{Title: "Confirmé", Width: 9},
	}
	width := 0
	for _, c := range columns {
		width += c.Width + 2
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithWidth(width),
		table.WithFocused(true),
		table.WithHeight(12),
	)
	return usersModel{api: api, table: t, loading: true}, loadUsersCmd(api)
}

func (m usersModel) update(msg tea.Msg) (usersModel, tea.Cmd) {
	switch msg := msg.(type) {
	case usersLoadedMsg:
		m.loading = false
		m.err = ""
		m.users = msg.users
		rows := make([]table.Row, 0, len(msg.users))
		for _, u := range msg.users {
			confirmed := "non"
			if u.Confirmed {
				confirmed = "oui"
			}
			rows = append(rows, table.Row{u.Email, u.Role, confirmed})
		}
		m.table.SetRows(rows)
		return m, nil

	case usersErrorMsg:
		m.loading = false
		m.err = msg.err.Error()
		return m, nil

	case tea.KeyPressMsg:
		return m.updateKey(msg)
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m usersModel) updateKey(msg tea.KeyPressMsg) (usersModel, tea.Cmd) {
	if m.deleting {
		m.deleting = false
		if msg.String() != "o" {
			return m, nil
		}
		u := m.users[m.table.Cursor()]
		return m, userActionCmd("Utilisateur "+u.Email+" supprimé", func() error { return m.api.DeleteUser(u.ID) })
	}

	switch msg.String() {
	case "n":
		return m, openUserForm(nil)
	case "r":
		m.loading = true
		return m, loadUsersCmd(m.api)
	case "esc", "q":
		return m, goTo(screenMenu)
	}

	if !m.loading && len(m.users) > 0 {
		u := m.users[m.table.Cursor()]
		switch msg.String() {
		case "e", "enter":
			return m, openUserForm(&u)
		case "c":
			return m, userActionCmd("Compte "+u.Email+" confirmé", func() error { return m.api.ConfirmUser(u.ID) })
		case "d":
			m.err = ""
			m.deleting = true
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m usersModel) view() string {
	s := "Utilisateurs\n\n"
	if m.loading {
		s += "Chargement…\n"
	} else {
		s += m.table.View() + "\n"
		s += fmt.Sprintf("%d utilisateur(s)\n", len(m.users))
	}
	if m.err != "" {
		s += style.Error.Render("✗ "+m.err) + "\n"
	}
	if m.deleting {
		return s + "\n" + style.Error.Render("Supprimer "+m.users[m.table.Cursor()].Email+" ? (o : oui • autre touche : non)")
	}
	return s + "\n" + style.Help.Render("n : nouveau • e : modifier • c : confirmer • d : supprimer • r : rafraîchir • esc : menu")
}