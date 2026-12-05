package mails

import (
	"context"
	"crypto/tls"
	"net"
	"net/smtp"
	"slices"

	"go.laravel.com/mail"
)

// SMTP is a mail transport, which Laravel Go does not include. It upgrades to
// TLS when the server offers STARTTLS; it does not support implicit TLS (465).
type SMTP struct {
	Host, Port         string
	Username, Password string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(s.Host, s.Port))
	if err != nil {
		return err
	}
	defer conn.Close()
	// net/smtp takes no context: closing the connection interrupts it.
	defer context.AfterFunc(ctx, func() { conn.Close() })()

	client, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		return err
	}
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: s.Host}); err != nil {
			return err
		}
	}
	if s.Username != "" {
		// PlainAuth refuses to send the password without TLS, except to localhost.
		if err := client.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return err
		}
	}

	if err := client.Mail(email.From.Email); err != nil {
		return err
	}
	// Bcc recipients go only here, never in the headers.
	for _, to := range slices.Concat(email.To, email.CC, email.BCC) {
		if err := client.Rcpt(to.Email); err != nil {
			return err
		}
	}

	body, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := body.Write(message); err != nil {
		return err
	}
	// The server accepts or refuses the message here.
	if err := body.Close(); err != nil {
		return err
	}
	// Already delivered: a failed goodbye must not make the job send it again.
	_ = client.Quit()

	return nil
}
