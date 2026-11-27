package mail

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
)

func TestLogSend(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	if err := (Log{}).Send("bob@x.fr", "Votre code Boutique", "Votre code : 123456"); err != nil {
		t.Fatalf("Send : %v", err)
	}
	for _, want := range []string{"bob@x.fr", "Votre code Boutique", "123456"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("log %q ne contient pas %q", buf.String(), want)
		}
	}
}

func TestSMTPSendUnreachable(t *testing.T) {
	err := SMTP{Addr: "127.0.0.1:1", From: "boutique@localhost"}.Send("bob@x.fr", "sujet", "corps")
	if err == nil || !strings.Contains(err.Error(), "bob@x.fr") {
		t.Errorf("erreur %v ; attendu une erreur qui mentionne le destinataire", err)
	}
}
