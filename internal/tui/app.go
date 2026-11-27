// Package tui est le socle commun des deux interfaces (client et administration).
//
// Avec Bubble Tea, un écran est un tea.Model : une interface à trois méthodes
// (Init, Update, View). App est le modèle racine : il affiche un seul écran à la fois,
// et change d'écran quand il reçoit un message Navigate.
package tui

import tea "charm.land/bubbletea/v2"

// Navigate demande à App d'afficher un autre écran.
type Navigate struct {
	To tea.Model
}

// GoTo renvoie la commande qui change d'écran.
func GoTo(screen tea.Model) tea.Cmd {
	return func() tea.Msg { return Navigate{To: screen} }
}

// App est le modèle racine d'une application.
type App struct {
	screen tea.Model
	size   tea.WindowSizeMsg // dernière taille connue du terminal
}

func NewApp(first tea.Model) App {
	return App{screen: first}
}

func (a App) Init() tea.Cmd {
	return a.screen.Init()
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" { // quitter fonctionne partout
			return a, tea.Quit
		}
	case tea.WindowSizeMsg:
		a.size = msg
	case Navigate:
		a.screen = msg.To
		size := a.size
		// Le nouvel écran démarre et reçoit la taille du terminal, qu'il n'a pas encore vue.
		return a, tea.Batch(a.screen.Init(), func() tea.Msg { return size })
	}

	var cmd tea.Cmd
	a.screen, cmd = a.screen.Update(msg)
	return a, cmd
}

func (a App) View() tea.View {
	v := a.screen.View()
	v.AltScreen = true // plein écran : le terminal est rendu tel quel à la sortie
	return v
}
