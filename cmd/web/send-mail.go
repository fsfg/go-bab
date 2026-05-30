package main

import (
	"log"

	"github.com/wneessen/go-mail"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
)

func listenForMail() {
	go func() {
		for {
			message := <-app.MailChan
			sendMessage(message)
		}
	}()
}

func sendMessage(m models.MailData) {
	client, err := mail.NewClient(
		// TODO:
		"localhost",
		mail.WithPort(1025),
		mail.WithTLSPolicy(mail.NoTLS),
		mail.WithSMTPAuth(mail.SMTPAuthNoAuth),
	)
	if err != nil {
		log.Fatalf("failed to create mail client: %s", err)
	}

	message := mail.NewMsg()

	if err = message.From(m.From); err != nil {
		app.ErrorLog.Printf("failed to set From address: %s", err)
	}

	if err = message.To(m.To); err != nil {
		app.ErrorLog.Printf("failed to set To address: %s", err)
	}

	message.Subject(m.Subject)
	message.SetBodyString(mail.TypeTextHTML, m.Content)

	if err := client.DialAndSend(message); err != nil {
		app.ErrorLog.Printf("failed to send email: %s", err)
	}
}
