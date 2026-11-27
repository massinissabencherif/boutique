package customer

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// authMode dit quel formulaire d'authentification afficher.
type authMode int

const (
	modeLogin authMode = iota
	modeRegister
	modeConfirm
	modeForgot
	modeReset
)

var authTitles = map[authMode]string{
	modeLogin:    "Connexion",
	modeRegister: "Créer un compte",
	modeConfirm:  "Confirmer mon compte",
	modeForgot:   "Mot de passe oublié",
	modeReset:    "Nouveau mot de passe",
}

// authInput contient les saisies. C'est un pointeur partagé : le formulaire écrit dedans,
// et on le garde quand on reconstruit le formulaire après une erreur.
type authInput struct {
	email, password, code string
}

// authScreen regroupe les cinq formulaires d'authentification : ils ne diffèrent que par leurs champs
// et par ce qui se passe en cas de succès.
type authScreen struct {
	c    *client.Client
	mode authMode
	in   *authInput
	form *huh.Form
	info string // message de succès (« un code vous a été envoyé… »)
	err  error
	busy bool // un appel à l'API est en cours
}

// Messages renvoyés par les appels à l'API.
type authDoneMsg struct {
	user shop.User
	err  error
}

type codeResentMsg struct{ err error }

func newAuth(c *client.Client, mode authMode, email, info string) authScreen {
	s := authScreen{c: c, mode: mode, in: &authInput{email: email}, info: info}
	s.form = s.buildForm()
	return s
}

// buildForm crée les champs du mode courant. Les validations reprennent les règles de shop :
// le client et le serveur appliquent exactement les mêmes.
func (s authScreen) buildForm() *huh.Form {
	email := huh.NewInput().Title("Email").Value(&s.in.email).Validate(func(v string) error {
		return shop.ValidateEmail(shop.NormalizeEmail(v))
	})
	password := huh.NewInput().Title("Mot de passe").EchoMode(huh.EchoModePassword).Value(&s.in.password)
	code := huh.NewInput().Title("Code reçu par email").CharLimit(6).Value(&s.in.code).Validate(huh.ValidateLength(6, 6))

	var fields []huh.Field
	switch s.mode {
	case modeLogin:
		fields = []huh.Field{email, password.Validate(huh.ValidateNotEmpty())}
	case modeRegister:
		fields = []huh.Field{email, password.Validate(shop.ValidatePassword)}
	case modeConfirm:
		fields = []huh.Field{email, code}
	case modeForgot:
		fields = []huh.Field{email}
	case modeReset:
		fields = []huh.Field{email, code, password.Title("Nouveau mot de passe").Validate(shop.ValidatePassword)}
	}
	return tui.NewForm(huh.NewGroup(fields...))
}

func (s authScreen) Init() tea.Cmd {
	return s.form.Init()
}

func (s authScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return s, tui.GoTo(newWelcome(s.c))
		case "ctrl+r":
			if s.mode == modeConfirm {
				return s, s.resendCode()
			}
		}
	case authDoneMsg:
		s.busy = false
		if msg.err != nil {
			s.err, s.info = msg.err, ""
			s.form = s.buildForm() // un formulaire terminé ne se relance pas : on en recrée un, saisies conservées
			return s, s.form.Init()
		}
		return s, s.next(msg.user)
	case codeResentMsg:
		s.err, s.info = msg.err, ""
		if msg.err == nil {
			s.info = "Si ce compte attend une confirmation, un nouveau code vient d'être envoyé."
		}
		return s, nil
	}

	var cmd tea.Cmd
	s.form, cmd = tui.UpdateForm(s.form, msg)
	if s.form.State == huh.StateCompleted && !s.busy {
		s.busy, s.err = true, nil
		return s, s.submit()
	}
	return s, cmd
}

// submit appelle l'API en arrière-plan ; le résultat revient sous forme d'authDoneMsg.
func (s authScreen) submit() tea.Cmd {
	c, in, mode := s.c, s.in, s.mode
	return func() tea.Msg {
		var u shop.User
		var err error
		switch mode {
		case modeLogin:
			u, err = c.Login(in.email, in.password)
		case modeRegister:
			err = c.Register(in.email, in.password)
		case modeConfirm:
			err = c.Confirm(in.email, in.code)
		case modeForgot:
			err = c.ForgotPassword(in.email)
		case modeReset:
			err = c.ResetPassword(in.email, in.code, in.password)
		}
		return authDoneMsg{user: u, err: err}
	}
}

// next choisit l'écran suivant après un succès.
func (s authScreen) next(u shop.User) tea.Cmd {
	switch s.mode {
	case modeRegister:
		return tui.GoTo(newAuth(s.c, modeConfirm, s.in.email, "Compte créé : un code de confirmation vous a été envoyé par email."))
	case modeConfirm:
		return tui.GoTo(newAuth(s.c, modeLogin, s.in.email, "Compte confirmé : vous pouvez vous connecter."))
	case modeForgot:
		return tui.GoTo(newAuth(s.c, modeReset, s.in.email, "Si ce compte existe, un code vous a été envoyé par email."))
	case modeReset:
		return tui.GoTo(newAuth(s.c, modeLogin, s.in.email, "Mot de passe changé : vous pouvez vous connecter."))
	default: // modeLogin
		return tui.GoTo(newMenu(s.c, u))
	}
}

func (s authScreen) resendCode() tea.Cmd {
	c, email := s.c, s.in.email
	return func() tea.Msg {
		return codeResentMsg{err: c.ResendConfirmation(email)}
	}
}

func (s authScreen) View() tea.View {
	body := s.form.View()
	if s.info != "" {
		body = tui.Success.Render("✓ "+s.info) + "\n\n" + body
	}
	if s.busy {
		body += "\n" + tui.Subtle.Render("Patientez…")
	}
	help := "entrée valider · tab champ suivant · esc retour"
	if s.mode == modeConfirm {
		help += " · ctrl+r renvoyer le code"
	}
	return tui.Page(authTitles[s.mode], body, help, s.err)
}
