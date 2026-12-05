package feature_test

import (
	"context"
	"net"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"

	"app/mails"
	"app/tests"
)

// smtpServer accepts one message and reports the commands and data it received.
// dataReply is its answer to the message.
func smtpServer(t *testing.T, dataReply string) (host, port string, received <-chan string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	out := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		var log strings.Builder
		defer func() { out <- log.String() }()
		c := textproto.NewConn(conn)
		c.PrintfLine("220 ready")
		for {
			line, err := c.ReadLine()
			if err != nil {
				return
			}
			log.WriteString(line + "\n")
			switch verb, _, _ := strings.Cut(line, " "); verb {
			case "DATA":
				c.PrintfLine("354 send it")
				data, err := c.ReadDotBytes()
				if err != nil {
					return
				}
				log.Write(data)
				c.PrintfLine("%s", dataReply)
			case "QUIT":
				c.PrintfLine("221 bye")
				return
			default:
				c.PrintfLine("250 ok")
			}
		}
	}()

	host, port, err = net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	return host, port, out
}

func TestTheSMTPMailerDelivers(t *testing.T) {
	host, port, received := smtpServer(t, "250 queued")
	client := tests.New(t, laraveltest.Env(map[string]string{
		"MAIL_MAILER": "smtp", "MAIL_HOST": host, "MAIL_PORT": port,
	}))

	err := mail.To(mail.Addr("owner@example.com")).
		BCC(mail.Addr("hidden@example.com")).
		Send(client.Context(), mail.Message{Subject: "Hello", Text: "The body."})
	if err != nil {
		t.Fatal(err)
	}

	got := <-received
	for _, want := range []string{"RCPT TO:<owner@example.com>", "RCPT TO:<hidden@example.com>", "Subject: Hello", "The body."} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Bcc:") {
		t.Errorf("the message reveals Bcc:\n%s", got)
	}
}

func TestSMTPReportsARefusedMessage(t *testing.T) {
	host, port, _ := smtpServer(t, "554 refused")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := mails.SMTP{Host: host, Port: port}.Send(ctx, &mail.Email{
		ID: "1", From: mail.Addr("app@example.com"), To: []mail.Address{mail.Addr("owner@example.com")}, Text: "x",
	})
	if err == nil {
		t.Fatal("expected an error")
	}
}
