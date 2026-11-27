package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// FormScreen est un écran « formulaire » réutilisable : on remplit le formulaire,
// l'action Submit s'exécute (appel à l'API), puis on passe à l'écran suivant.
//
// Il est paramétré par des fonctions (closures) : chaque formulaire de l'application
// ne décrit que ce qui lui est propre.
type FormScreen struct {
	Title  string
	Info   string           // message affiché au-dessus du formulaire (facultatif)
	Build  func() *huh.Form // construit le formulaire ; les saisies vivent dans des variables capturées
	Submit func() error     // action lancée à la validation, en arrière-plan
	Done   func() tea.Cmd   // écran suivant après un succès
	Back   func() tea.Cmd   // touche esc ; nil = pas de retour possible

	form *huh.Form
	err  error
	busy bool // Submit est en cours
}

// formDoneMsg porte le résultat de Submit.
type formDoneMsg struct{ err error }

// NewFormScreen prépare l'écran décrit par s.
func NewFormScreen(s FormScreen) FormScreen {
	s.form = s.Build()
	return s
}

func (s FormScreen) Init() tea.Cmd {
	return s.form.Init()
}

func (s FormScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "esc" && s.Back != nil {
			return s, s.Back()
		}
	case formDoneMsg:
		s.busy = false
		if msg.err == nil {
			return s, s.Done()
		}
		s.err, s.Info = msg.err, ""
		s.form = s.Build() // un formulaire terminé ne se relance pas : on le recrée, saisies conservées
		return s, s.form.Init()
	}

	var cmd tea.Cmd
	s.form, cmd = UpdateForm(s.form, msg)
	if s.form.State == huh.StateCompleted && !s.busy {
		s.busy, s.err = true, nil
		return s, s.submit()
	}
	return s, cmd
}

// submit exécute Submit en arrière-plan : l'interface reste réactive pendant l'appel à l'API.
func (s FormScreen) submit() tea.Cmd {
	submit := s.Submit
	return func() tea.Msg { return formDoneMsg{err: submit()} }
}

func (s FormScreen) View() tea.View {
	body := s.form.View()
	if s.Info != "" {
		body = Success.Render("✓ "+s.Info) + "\n\n" + body
	}
	if s.busy {
		body += "\n" + Subtle.Render("Patientez…")
	}
	help := "entrée valider · tab champ suivant"
	if s.Back != nil {
		help += " · esc retour"
	}
	return Page(s.Title, body, help, s.err)
}
