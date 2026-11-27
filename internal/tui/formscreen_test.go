package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// newTestFormScreen crée un écran formulaire dont les fonctions « suivant » et « retour »
// renvoient des messages reconnaissables.
func newTestFormScreen(submitErr error) FormScreen {
	name := new(string)
	return NewFormScreen(FormScreen{
		Title: "Test",
		Build: func() *huh.Form {
			return NewForm(huh.NewGroup(huh.NewInput().Title("Nom").Value(name)))
		},
		Submit: func() error { return submitErr },
		Done:   func() tea.Cmd { return func() tea.Msg { return "suivant" } },
		Back:   func() tea.Cmd { return func() tea.Msg { return "retour" } },
	})
}

func TestFormScreenSuccessGoesNext(t *testing.T) {
	s := newTestFormScreen(nil)
	_, cmd := s.Update(formDoneMsg{err: nil})
	if cmd == nil || cmd() != "suivant" {
		t.Error("après un succès, l'écran ne passe pas à la suite")
	}
}

func TestFormScreenErrorIsShown(t *testing.T) {
	s := newTestFormScreen(nil)
	model, _ := s.Update(formDoneMsg{err: errors.New("email déjà utilisé")})
	if v := model.View(); !strings.Contains(v.Content, "email déjà utilisé") {
		t.Errorf("l'erreur n'est pas affichée : %q", v.Content)
	}
	if model.(FormScreen).form.State != huh.StateNormal {
		t.Error("après une erreur, le formulaire n'est pas réouvert")
	}
}

func TestFormScreenEscGoesBack(t *testing.T) {
	s := newTestFormScreen(nil)
	_, cmd := s.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if cmd == nil || cmd() != "retour" {
		t.Error("esc ne ramène pas à l'écran précédent")
	}
}

func TestFormScreenSubmitRunsInBackground(t *testing.T) {
	s := newTestFormScreen(errors.New("refusé"))
	msg := s.submit()()
	if done, ok := msg.(formDoneMsg); !ok || done.err == nil || done.err.Error() != "refusé" {
		t.Errorf("submit renvoie %v ; attendu formDoneMsg avec l'erreur « refusé »", msg)
	}
}
