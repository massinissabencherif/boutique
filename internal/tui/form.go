package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// NewForm crée un formulaire huh avec la présentation commune aux deux applications.
func NewForm(groups ...*huh.Group) *huh.Form {
	return huh.NewForm(groups...).
		WithWidth(60).
		WithShowHelp(true).
		WithTheme(huh.ThemeFunc(huh.ThemeCharm))
}

// UpdateForm transmet un message au formulaire et renvoie le formulaire mis à jour.
// (form.Update renvoie un huh.Model : on le reconvertit en *huh.Form.)
func UpdateForm(form *huh.Form, msg tea.Msg) (*huh.Form, tea.Cmd) {
	model, cmd := form.Update(msg)
	if f, ok := model.(*huh.Form); ok {
		form = f
	}
	return form, cmd
}
