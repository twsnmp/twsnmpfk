package notify

import (
	"bufio"
	"net"
	"strings"
	"testing"

	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/wneessen/go-mail"
)

func TestSanitizeHELO(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "simple ascii", in: "myhost", want: "myhost"},
		{name: "fqdn ascii", in: "pc-01.example.com", want: "pc-01.example.com"},
		{name: "uppercase and digits", in: "WIN11-PC01", want: "WIN11-PC01"},
		{name: "japanese hostname", in: "営業用PC", want: defaultSMTPHelo},
		{name: "japanese fullwidth", in: "パソコン", want: defaultSMTPHelo},
		{name: "japanese with domain", in: "開発PC.local", want: defaultSMTPHelo},
		{name: "empty", in: "", want: defaultSMTPHelo},
		{name: "contains space", in: "my pc", want: defaultSMTPHelo},
		{name: "underscore", in: "my_host", want: defaultSMTPHelo},
		{name: "leading hyphen", in: "-myhost", want: defaultSMTPHelo},
		{name: "trailing hyphen", in: "myhost-", want: defaultSMTPHelo},
		{name: "leading dot", in: ".example.com", want: defaultSMTPHelo},
		{name: "trailing dot", in: "example.com.", want: defaultSMTPHelo},
		{name: "double dot", in: "a..b", want: defaultSMTPHelo},
		{name: "label too long", in: strings.Repeat("a", 64), want: defaultSMTPHelo},
		{name: "label max length", in: strings.Repeat("a", 63), want: strings.Repeat("a", 63)},
		{name: "total too long", in: strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 62), want: defaultSMTPHelo},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := sanitizeHELO(tc.in); got != tc.want {
				t.Errorf("sanitizeHELO(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestApplySafeMessageID(t *testing.T) {
	msg := mail.NewMsg()
	applySafeMessageID(msg, "営業用PC")
	id := strings.Trim(msg.GetMessageID(), "<>")
	if id == "" {
		t.Fatal("expected non-empty Message-ID")
	}
	if !strings.HasSuffix(id, "@"+defaultSMTPHelo) {
		t.Errorf("Message-ID = %q, want suffix @%s", id, defaultSMTPHelo)
	}
	if len(id) <= len("@"+defaultSMTPHelo) {
		t.Errorf("Message-ID = %q missing random local part", id)
	}

	msgASCII := mail.NewMsg()
	applySafeMessageID(msgASCII, "monitor.example.com")
	idASCII := strings.Trim(msgASCII.GetMessageID(), "<>")
	if !strings.HasSuffix(idASCII, "@monitor.example.com") {
		t.Errorf("Message-ID = %q, want suffix @monitor.example.com", idASCII)
	}
	if idASCII == id {
		t.Errorf("expected unique Message-IDs, both were %q", id)
	}
}

func TestSendTestMailSMTPUsesSafeHELOAndMessageID(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln.Close()

	heloCh := make(chan string, 1)
	msgIDCh := make(chan string, 1)
	errCh := make(chan error, 1)

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			errCh <- err
			return
		}
		defer conn.Close()

		br := bufio.NewReader(conn)
		write := func(s string) {
			_, _ = conn.Write([]byte(s + "\r\n"))
		}

		write("220 mock.local ESMTP ready")
		inData := false
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimRight(line, "\r\n")
			if inData {
				if line == "." {
					inData = false
					write("250 2.0.0 OK")
					continue
				}
				if strings.HasPrefix(strings.ToLower(line), "message-id:") {
					msgIDCh <- strings.TrimSpace(line[len("message-id:"):])
				}
				continue
			}
			upper := strings.ToUpper(line)
			switch {
			case strings.HasPrefix(upper, "EHLO "):
				heloCh <- strings.TrimSpace(line[5:])
				write("250-mock.local")
				write("250 SIZE 10240000")
			case strings.HasPrefix(upper, "HELO "):
				heloCh <- strings.TrimSpace(line[5:])
				write("250 mock.local")
			case strings.HasPrefix(upper, "MAIL FROM:"):
				write("250 2.1.0 OK")
			case strings.HasPrefix(upper, "RCPT TO:"):
				write("250 2.1.5 OK")
			case upper == "DATA":
				inData = true
				write("354 Start mail input")
			case upper == "QUIT":
				write("221 2.0.0 Bye")
				return
			default:
				write("250 OK")
			}
		}
	}()

	conf := &datastore.NotifyConfEnt{
		Provider:           "smtp",
		MailServer:         ln.Addr().String(),
		InsecureSkipVerify: true,
		MailFrom:           "from@example.com",
		MailTo:             "to@example.com",
		Subject:            "HELO test",
	}

	if err := sendTestMailSMTP(conf); err != nil {
		t.Fatalf("sendTestMailSMTP failed: %v", err)
	}

	select {
	case err := <-errCh:
		t.Fatalf("mock SMTP server error: %v", err)
	default:
	}

	helo := <-heloCh
	if sanitizeHELO(helo) != helo {
		t.Errorf("HELO %q is not a valid ASCII hostname", helo)
	}
	msgID := <-msgIDCh
	msgID = strings.Trim(msgID, "<>")
	parts := strings.SplitN(msgID, "@", 2)
	if len(parts) != 2 || sanitizeHELO(parts[1]) != parts[1] {
		t.Errorf("Message-ID %q does not have a valid ASCII host part", msgID)
	}
}
