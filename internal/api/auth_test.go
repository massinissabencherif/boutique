package api

import (
	"net/http"
	"testing"
	"time"

	"boutique/internal/shop"
)

func TestRegisterConfirmLogin(t *testing.T) {
	ts, _, fm := newTestAPI(t)

	creds := shop.Credentials{Email: " Bob@X.fr ", Password: "secret123"}
	if code := call(t, ts, "POST", "/auth/register", "", creds, nil); code != http.StatusCreated {
		t.Fatalf("register → %d ; attendu 201", code)
	}
	if code := call(t, ts, "POST", "/auth/login", "", shop.Credentials{Email: "bob@x.fr", Password: "secret123"}, nil); code != http.StatusForbidden {
		t.Errorf("login avant confirmation → %d ; attendu 403", code)
	}
	if code := call(t, ts, "POST", "/auth/confirm", "", shop.CodeRequest{Email: "bob@x.fr", Code: "000000"}, nil); code != http.StatusBadRequest {
		t.Errorf("confirm avec un mauvais code → %d ; attendu 400", code)
	}
	if code := call(t, ts, "POST", "/auth/confirm", "", shop.CodeRequest{Email: "BOB@x.fr", Code: fm.code(t, "bob@x.fr")}, nil); code != http.StatusNoContent {
		t.Fatalf("confirm → %d ; attendu 204", code)
	}

	token := login(t, ts, "bob@x.fr", "secret123")
	var me shop.User
	if code := call(t, ts, "GET", "/me", token, nil, &me); code != http.StatusOK || me.Email != "bob@x.fr" || me.Role != shop.RoleCustomer {
		t.Errorf("GET /me → %d %+v ; attendu 200 bob@x.fr client", code, me)
	}
	if code := call(t, ts, "GET", "/me", "", nil, nil); code != http.StatusUnauthorized {
		t.Errorf("GET /me sans jeton → %d ; attendu 401", code)
	}
	if code := call(t, ts, "GET", "/me", "faux", nil, nil); code != http.StatusUnauthorized {
		t.Errorf("GET /me avec un faux jeton → %d ; attendu 401", code)
	}
}

func TestLoginFailures(t *testing.T) {
	ts, _, fm := newTestAPI(t)
	signup(t, ts, fm, "bob@x.fr")

	tests := []struct {
		name  string
		creds shop.Credentials
	}{
		{"mauvais mot de passe", shop.Credentials{Email: "bob@x.fr", Password: "mauvais123"}},
		{"email inconnu", shop.Credentials{Email: "inconnu@x.fr", Password: "secret123"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code := call(t, ts, "POST", "/auth/login", "", tt.creds, nil); code != http.StatusUnauthorized {
				t.Errorf("login → %d ; attendu 401", code)
			}
		})
	}
}

func TestRegisterValidation(t *testing.T) {
	ts, _, fm := newTestAPI(t)
	signup(t, ts, fm, "bob@x.fr")

	tests := []struct {
		name  string
		creds shop.Credentials
		want  int
	}{
		{"email invalide", shop.Credentials{Email: "bob", Password: "secret123"}, http.StatusBadRequest},
		{"mot de passe trop court", shop.Credentials{Email: "carole@x.fr", Password: "1234567"}, http.StatusBadRequest},
		// Point de vigilance n°4 : même adresse avec d'autres majuscules → déjà prise.
		{"email déjà pris", shop.Credentials{Email: "BOB@x.fr", Password: "secret123"}, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code := call(t, ts, "POST", "/auth/register", "", tt.creds, nil); code != tt.want {
				t.Errorf("register → %d ; attendu %d", code, tt.want)
			}
		})
	}
}

func TestMalformedJSON(t *testing.T) {
	ts, _, _ := newTestAPI(t)
	resp, err := http.Post(ts.URL+"/auth/register", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("corps vide → %d ; attendu 400", resp.StatusCode)
	}
}

// Point de vigilance n°1 : un code expiré est refusé, et on peut en redemander un.
func TestExpiredConfirmationCode(t *testing.T) {
	ts, srv, fm := newTestAPI(t)
	call(t, ts, "POST", "/auth/register", "", shop.Credentials{Email: "bob@x.fr", Password: "secret123"}, nil)
	oldCode := fm.code(t, "bob@x.fr")

	srv.Now = func() time.Time { return testNow.Add(16 * time.Minute) }
	if code := call(t, ts, "POST", "/auth/confirm", "", shop.CodeRequest{Email: "bob@x.fr", Code: oldCode}, nil); code != http.StatusBadRequest {
		t.Errorf("code expiré → %d ; attendu 400", code)
	}

	if code := call(t, ts, "POST", "/auth/resend-confirmation", "", shop.EmailRequest{Email: "bob@x.fr"}, nil); code != http.StatusNoContent {
		t.Fatalf("resend-confirmation → %d ; attendu 204", code)
	}
	if code := call(t, ts, "POST", "/auth/confirm", "", shop.CodeRequest{Email: "bob@x.fr", Code: fm.code(t, "bob@x.fr")}, nil); code != http.StatusNoContent {
		t.Errorf("confirm avec le nouveau code → %d ; attendu 204", code)
	}

	// Compte déjà confirmé ou inconnu : 204 sans email.
	delete(fm.last, "bob@x.fr")
	for _, email := range []string{"bob@x.fr", "inconnu@x.fr"} {
		if code := call(t, ts, "POST", "/auth/resend-confirmation", "", shop.EmailRequest{Email: email}, nil); code != http.StatusNoContent {
			t.Errorf("resend-confirmation %s → %d ; attendu 204", email, code)
		}
		if _, sent := fm.last[email]; sent {
			t.Errorf("un email a été envoyé à %s", email)
		}
	}
}

func TestForgotAndResetPassword(t *testing.T) {
	ts, _, fm := newTestAPI(t)

	if code := call(t, ts, "POST", "/auth/forgot-password", "", shop.EmailRequest{Email: "inconnu@x.fr"}, nil); code != http.StatusNoContent {
		t.Errorf("forgot-password email inconnu → %d ; attendu 204", code)
	}
	if _, sent := fm.last["inconnu@x.fr"]; sent {
		t.Error("un email a été envoyé à une adresse inconnue")
	}

	oldToken := signup(t, ts, fm, "bob@x.fr")
	if code := call(t, ts, "POST", "/auth/forgot-password", "", shop.EmailRequest{Email: "Bob@x.fr"}, nil); code != http.StatusNoContent {
		t.Fatalf("forgot-password → %d ; attendu 204", code)
	}
	resetCode := fm.code(t, "bob@x.fr")

	short := shop.ResetRequest{Email: "bob@x.fr", Code: resetCode, Password: "court"}
	if code := call(t, ts, "POST", "/auth/reset-password", "", short, nil); code != http.StatusBadRequest {
		t.Errorf("reset avec un mot de passe trop court → %d ; attendu 400", code)
	}
	reset := shop.ResetRequest{Email: "bob@x.fr", Code: resetCode, Password: "nouveau123"}
	if code := call(t, ts, "POST", "/auth/reset-password", "", reset, nil); code != http.StatusNoContent {
		t.Fatalf("reset-password → %d ; attendu 204", code)
	}

	if code := call(t, ts, "GET", "/me", oldToken, nil, nil); code != http.StatusUnauthorized {
		t.Errorf("ancienne session après reset → %d ; attendu 401", code)
	}
	if code := call(t, ts, "POST", "/auth/login", "", shop.Credentials{Email: "bob@x.fr", Password: "secret123"}, nil); code != http.StatusUnauthorized {
		t.Errorf("login avec l'ancien mot de passe → %d ; attendu 401", code)
	}
	login(t, ts, "bob@x.fr", "nouveau123")

	// Point de vigilance n°1 : le code ne sert qu'une fois.
	if code := call(t, ts, "POST", "/auth/reset-password", "", reset, nil); code != http.StatusBadRequest {
		t.Errorf("code réutilisé → %d ; attendu 400", code)
	}
	unknown := shop.ResetRequest{Email: "inconnu@x.fr", Code: resetCode, Password: "nouveau123"}
	if code := call(t, ts, "POST", "/auth/reset-password", "", unknown, nil); code != http.StatusBadRequest {
		t.Errorf("reset pour un email inconnu → %d ; attendu 400", code)
	}
}

func TestLogout(t *testing.T) {
	ts, _, fm := newTestAPI(t)
	token := signup(t, ts, fm, "bob@x.fr")
	if code := call(t, ts, "POST", "/auth/logout", token, nil, nil); code != http.StatusNoContent {
		t.Fatalf("logout → %d ; attendu 204", code)
	}
	if code := call(t, ts, "GET", "/me", token, nil, nil); code != http.StatusUnauthorized {
		t.Errorf("GET /me après logout → %d ; attendu 401", code)
	}
}
