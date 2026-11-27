// Package mail envoie les emails de la boutique (codes de confirmation et de réinitialisation).
//
// Il propose deux façons d'envoyer : SMTP, vers un vrai serveur d'emails, et Log,
// qui écrit l'email dans les logs du serveur (pratique en développement).
// Les deux ont la même méthode Send : l'API les utilise sans savoir laquelle elle a reçue.
package mail

import (
	"fmt"
	"log"
	"net/smtp"
)

// SMTP envoie les emails via un serveur SMTP (par exemple Mailpit sur localhost:1025).
type SMTP struct {
	Addr string // hôte:port
	From string
}

func (m SMTP) Send(to, subject, body string) error {
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
		m.From, to, subject, body)
	if err := smtp.SendMail(m.Addr, nil, m.From, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("envoi de l'email à %s : %w", to, err)
	}
	return nil
}

// Log écrit les emails dans les logs au lieu de les envoyer.
type Log struct{}

func (Log) Send(to, subject, body string) error {
	log.Printf("[mail] à %s — %s\n%s", to, subject, body)
	return nil
}
