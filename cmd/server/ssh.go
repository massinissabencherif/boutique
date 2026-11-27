package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"
)

// newSSHServer crée un serveur SSH qui ouvre une interface (client ou admin) à chaque connexion.
//
// Tout le monde peut se connecter en SSH : la vraie identification (email + mot de passe)
// se fait ensuite dans l'interface, exactement comme en local.
func newSSHServer(addr string, newModel func() tea.Model) (*ssh.Server, error) {
	// Une session SSH = un programme Bubble Tea neuf, avec son propre client HTTP (donc sa propre connexion).
	handler := func(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
		return newModel(), nil
	}
	return wish.NewServer(
		wish.WithAddress(addr),
		wish.WithHostKeyPath(".ssh/boutique_ed25519"), // clé du serveur, générée au premier lancement
		// N'importe quelle clé publique, ou à défaut n'importe quel mot de passe SSH, est acceptée.
		wish.WithPublicKeyAuth(func(ctx ssh.Context, key ssh.PublicKey) bool { return true }),
		wish.WithPasswordAuth(func(ctx ssh.Context, password string) bool { return true }),
		wish.WithMiddleware(
			bubbletea.Middleware(handler),
			activeterm.Middleware(), // refuse les connexions sans terminal (ssh sans -t)
			logging.Middleware(),
		),
	)
}
