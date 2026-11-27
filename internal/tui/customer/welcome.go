package customer

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"boutique/internal/client"
	"boutique/internal/tui"
)

// welcome est l'écran d'accueil : on choisit de se connecter, de s'inscrire, etc.
type welcome struct {
	c      *client.Client
	form   *huh.Form
	choice *string // pointeur : le formulaire écrit dedans, même quand l'écran est copié
}

func newWelcome(c *client.Client) welcome {
	choice := new(string)
	form := tui.NewForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Que voulez-vous faire ?").
			Options(
				huh.NewOption("Se connecter", "login"),
				huh.NewOption("Créer un compte", "register"),
				huh.NewOption("Confirmer mon compte", "confirm"),
				huh.NewOption("Mot de passe oublié", "forgot"),
				huh.NewOption("Quitter", "quit"),
			).
			Value(choice),
	))
	return welcome{c: c, form: form, choice: choice}
}

func (w welcome) Init() tea.Cmd {
	return w.form.Init()
}

func (w welcome) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	w.form, cmd = tui.UpdateForm(w.form, msg)
	if w.form.State != huh.StateCompleted {
		return w, cmd
	}
	switch *w.choice {
	case "login":
		return w, tui.GoTo(newAuth(w.c, modeLogin, "", ""))
	case "register":
		return w, tui.GoTo(newAuth(w.c, modeRegister, "", ""))
	case "confirm":
		return w, tui.GoTo(newAuth(w.c, modeConfirm, "", ""))
	case "forgot":
		return w, tui.GoTo(newAuth(w.c, modeForgot, "", ""))
	default:
		return w, tea.Quit
	}
}

func (w welcome) View() tea.View {
	return tui.Page("Bienvenue", w.form.View(), "ctrl+c quitter", nil)
}
