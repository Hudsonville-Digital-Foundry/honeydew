package mails

import (
	"bufio"
	"net"
	"strings"
	"testing"

	"go.laravel.com/mail"
)

func TestSMTPDeliversTheMessage(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	heard := make(chan string, 1)
	go func() {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		defer connection.Close()
		say := func(line string) { _, _ = connection.Write([]byte(line + "\r\n")) }
		say("220 ready")
		all, data := strings.Builder{}, false
		for lines := bufio.NewScanner(connection); lines.Scan(); {
			line := lines.Text()
			all.WriteString(line + "\n")
			switch {
			case data && line != ".":
			case data:
				data = false
				say("250 kept")
			case strings.HasPrefix(line, "EHLO"):
				say("250-hello\r\n250 AUTH PLAIN")
			case strings.HasPrefix(line, "AUTH"):
				say("235 welcome")
			case line == "DATA":
				data = true
				say("354 go on")
			case line == "QUIT":
				say("221 bye")
				heard <- all.String()
				return
			default:
				say("250 ok")
			}
		}
	}()

	_, port, _ := net.SplitHostPort(listener.Addr().String())
	err = SMTP{Host: "127.0.0.1", Port: port, Username: "sam", Password: "secret"}.Send(t.Context(), &mail.Email{
		From: mail.Addr("house@home.test"), To: []mail.Address{mail.Addr("olive@home.test")}, Subject: "The house needs you", Text: "Change the filter",
	})
	if err != nil {
		t.Fatal(err)
	}
	conversation := <-heard
	for _, want := range []string{"AUTH PLAIN", "MAIL FROM:<house@home.test>", "RCPT TO:<olive@home.test>", "Subject: The house needs you", "Change the filter"} {
		if !strings.Contains(conversation, want) {
			t.Errorf("the server never heard %q:\n%s", want, conversation)
		}
	}
}
