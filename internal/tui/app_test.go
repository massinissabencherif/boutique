package tui

import (
	"errors"
	"strings"
	"testing"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
)

// fakeScreen est un écran minimal qui retient le dernier message reçu.
type fakeScreen struct {
	name string
	last tea.Msg
}

func (s fakeScreen) Init() tea.Cmd { return nil }

func (s fakeScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	s.last = msg
	return s, nil
}

func (s fakeScreen) View() tea.View { return tea.NewView("écran " + s.name) }

func TestAppShowsCurrentScreen(t *testing.T) {
	app := NewApp(fakeScreen{name: "A"})
	v := app.View()
	if v.Content != "écran A" || !v.AltScreen {
		t.Errorf("View = %q (plein écran %v) ; attendu « écran A » en plein écran", v.Content, v.AltScreen)
	}
}

func TestAppNavigate(t *testing.T) {
	var app tea.Model = NewApp(fakeScreen{name: "A"})
	app, _ = app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	msg := GoTo(fakeScreen{name: "B"})() // la commande produit le message Navigate
	app, cmd := app.Update(msg)
	if got := app.View().Content; got != "écran B" {
		t.Fatalf("après Navigate : %q ; attendu « écran B »", got)
	}
	if cmd == nil {
		t.Fatal("Navigate ne renvoie aucune commande ; attendu l'envoi de la taille de la fenêtre")
	}
	// Le nouvel écran reçoit la taille connue de la fenêtre.
	sizeMsg := findSize(cmd)
	if sizeMsg == nil || sizeMsg.Width != 80 {
		t.Errorf("taille transmise = %v ; attendu 80x24", sizeMsg)
	}
}

func TestAppForwardsMessages(t *testing.T) {
	var app tea.Model = NewApp(fakeScreen{name: "A"})
	app, _ = app.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	screen := app.(App).screen.(fakeScreen)
	if key, ok := screen.last.(tea.KeyPressMsg); !ok || key.String() != "x" {
		t.Errorf("l'écran a reçu %v ; attendu la touche x", screen.last)
	}
}

func TestAppQuitsOnCtrlC(t *testing.T) {
	app := NewApp(fakeScreen{name: "A"})
	_, cmd := app.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("ctrl+c : aucune commande ; attendu tea.Quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("ctrl+c ne quitte pas l'application")
	}
}

func TestPage(t *testing.T) {
	v := Page("Titre", "contenu", "aide", errors.New("oups"))
	for _, want := range []string{"Titre", "contenu", "aide", "oups"} {
		if !strings.Contains(v.Content, want) {
			t.Errorf("Page ne contient pas %q : %q", want, v.Content)
		}
	}
	if v := Page("Titre", "contenu", "", nil); strings.Contains(v.Content, "oups") {
		t.Error("une erreur s'affiche alors qu'il n'y en a pas")
	}
}

// findSize exécute cmd (et les commandes groupées qu'il contient) et renvoie le premier WindowSizeMsg trouvé.
func findSize(cmd tea.Cmd) *tea.WindowSizeMsg {
	if cmd == nil {
		return nil
	}
	switch msg := cmd().(type) {
	case tea.WindowSizeMsg:
		return &msg
	case tea.BatchMsg:
		for _, c := range msg {
			if found := findSize(c); found != nil {
				return found
			}
		}
	}
	return nil
}

func TestNewTableShowsRows(t *testing.T) {
	tbl := NewTable([]table.Column{{Title: "Nom", Width: 10}}, []table.Row{{"Clavier"}, {"Souris"}})
	view := tbl.View()
	for _, want := range []string{"Nom", "Clavier", "Souris"} {
		if !strings.Contains(view, want) {
			t.Errorf("le tableau n'affiche pas %q :\n%s", want, view)
		}
	}
	tbl.SetRows([]table.Row{{"Café"}})
	if view := tbl.View(); !strings.Contains(view, "Café") {
		t.Errorf("après SetRows, le tableau n'affiche pas Café :\n%s", view)
	}
}

func TestValidateQuantity(t *testing.T) {
	tests := []struct {
		input string
		ok    bool
	}{
		{"1", true}, {"12", true}, {"999", true}, {"1000", false}, {"0", false}, {"-2", false}, {"deux", false}, {"", false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if (ValidateQuantity(tt.input) == nil) != tt.ok {
				t.Errorf("ValidateQuantity(%q) : accepté = %v ; attendu %v", tt.input, !tt.ok, tt.ok)
			}
		})
	}
}
