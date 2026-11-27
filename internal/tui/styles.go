package tui

import (
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Styles communs aux deux applications.
var (
	Title      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5F87")).MarginBottom(1)
	Subtle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#8A8A8A"))
	ErrorStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF4D4D"))
	Success    = lipgloss.NewStyle().Foreground(lipgloss.Color("#3DDC84"))
	Help       = lipgloss.NewStyle().Faint(true).MarginTop(1)
	frame      = lipgloss.NewStyle().Padding(1, 2)
)

// Page met en forme un écran : titre, contenu, erreur éventuelle en rouge, aide en bas.
func Page(title, body, help string, err error) tea.View {
	var b strings.Builder
	b.WriteString(Title.Render("🛒 Boutique · " + title))
	b.WriteString("\n")
	b.WriteString(body)
	if err != nil {
		b.WriteString("\n\n")
		b.WriteString(ErrorStyle.Render("✗ " + err.Error()))
	}
	if help != "" {
		b.WriteString("\n")
		b.WriteString(Help.Render(help))
	}
	return tea.NewView(frame.Render(b.String()))
}

// NewTable crée un tableau navigable au clavier (flèches haut/bas).
func NewTable(cols []table.Column, rows []table.Row) table.Model {
	styles := table.DefaultStyles()
	styles.Header = styles.Header.Bold(true).Foreground(lipgloss.Color("#FF5F87"))
	styles.Selected = styles.Selected.Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#5F5FD7"))
	// Sans largeur, le tableau (bubbles v2) coupe toutes ses lignes : on la calcule à partir des colonnes,
	// en comptant la marge de chaque cellule.
	width := 0
	for _, col := range cols {
		width += col.Width + 2
	}
	return table.New(
		table.WithColumns(cols),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(12),
		table.WithWidth(width),
		table.WithStyles(styles),
	)
}
