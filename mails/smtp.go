// Package mails sends email through an ordinary SMTP server.
package mails

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/smtp"
	"time"

	"go.laravel.com/mail"
)

// SMTP sends email through a mail server. Port 465 uses TLS from the start. Any other port turns
// on TLS when the server offers it, and a password is never sent without TLS except to this
// machine.
type SMTP struct {
	Host     string
	Port     string
	Username string
	Password string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	if s.Host == "" {
		return errors.New("mails: set MAIL_HOST to send email with smtp")
	}
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	dialer := &net.Dialer{Timeout: 10 * time.Second}
	connection, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(s.Host, s.Port))
	if err != nil {
		return err
	}
	if err := connection.SetDeadline(time.Now().Add(time.Minute)); err != nil {
		return errors.Join(err, connection.Close())
	}
	secure := &tls.Config{ServerName: s.Host}
	if s.Port == "465" {
		connection = tls.Client(connection, secure)
	}

	client, err := smtp.NewClient(connection, s.Host)
	if err != nil {
		return errors.Join(err, connection.Close())
	}
	defer client.Close()

	if offered, _ := client.Extension("STARTTLS"); offered && s.Port != "465" {
		if err := client.StartTLS(secure); err != nil {
			return err
		}
	}
	if s.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return err
		}
	}

	if err := client.Mail(email.From.Email); err != nil {
		return err
	}
	for _, recipients := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, to := range recipients {
			if err := client.Rcpt(to.Email); err != nil {
				return err
			}
		}
	}
	body, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := body.Write(message); err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return err
	}

	return client.Quit()
}
