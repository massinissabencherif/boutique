package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"boutique/internal/shop"
	"boutique/internal/store"
)

// testNow est l'heure de référence des tests : le 27/11/2026 à midi.
var testNow = time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)

// fakeMail remplace l'envoi d'emails : il garde le dernier message envoyé à chaque adresse.
type fakeMail struct {
	last map[string]string
}

func (f *fakeMail) Send(to, subject, body string) error {
	f.last[to] = body
	return nil
}

// code extrait le code à 6 chiffres du dernier email envoyé à `to`.
func (f *fakeMail) code(t *testing.T, to string) string {
	t.Helper()
	code := regexp.MustCompile(`\d{6}`).FindString(f.last[to])
	if code == "" {
		t.Fatalf("aucun code dans le dernier email envoyé à %s : %q", to, f.last[to])
	}
	return code
}

// newTestAPI démarre l'API sur un serveur de test, avec une base neuve et l'horloge fixée à testNow.
func newTestAPI(t *testing.T) (*httptest.Server, *Server, *fakeMail) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })

	fm := &fakeMail{last: make(map[string]string)}
	srv := &Server{Store: st, Mail: fm, Now: func() time.Time { return testNow }}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts, srv, fm
}

// call envoie une requête JSON et décode la réponse dans out (si out n'est pas nil).
// Il renvoie le code HTTP.
func call(t *testing.T, ts *httptest.Server, method, path, token string, body, out any) int {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, ts.URL+path, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil && resp.StatusCode < 300 {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("%s %s : réponse illisible : %v", method, path, err)
		}
	}
	return resp.StatusCode
}

// signup inscrit, confirme et connecte un client ; renvoie son jeton.
func signup(t *testing.T, ts *httptest.Server, fm *fakeMail, email string) string {
	t.Helper()
	creds := shop.Credentials{Email: email, Password: "secret123"}
	if code := call(t, ts, "POST", "/auth/register", "", creds, nil); code != http.StatusCreated {
		t.Fatalf("register %s → %d", email, code)
	}
	confirm := shop.CodeRequest{Email: email, Code: fm.code(t, email)}
	if code := call(t, ts, "POST", "/auth/confirm", "", confirm, nil); code != http.StatusNoContent {
		t.Fatalf("confirm %s → %d", email, code)
	}
	return login(t, ts, email, "secret123")
}

// login connecte un utilisateur et renvoie son jeton.
func login(t *testing.T, ts *httptest.Server, email, password string) string {
	t.Helper()
	var resp shop.LoginResponse
	if code := call(t, ts, "POST", "/auth/login", "", shop.Credentials{Email: email, Password: password}, &resp); code != http.StatusOK {
		t.Fatalf("login %s → %d", email, code)
	}
	return resp.Token
}
