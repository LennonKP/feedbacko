package mail

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"feedbacko/internal/collaboration"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

type SMTP struct{ Address, Username, Password, From string }

func (s SMTP) Send(ctx context.Context, msg collaboration.Mail) error {
	from, err := mail.ParseAddress(s.From)
	if err != nil {
		return fmt.Errorf("remetente SMTP inválido")
	}
	to, err := mail.ParseAddress(msg.To)
	if err != nil {
		return fmt.Errorf("destinatário inválido")
	}
	host, _, err := net.SplitHostPort(s.Address)
	if err != nil {
		return fmt.Errorf("endereço SMTP inválido")
	}
	conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", s.Address)
	if err != nil {
		return fmt.Errorf("servidor SMTP indisponível")
	}
	defer conn.Close()
	deadline := time.Now().Add(15 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	conn.SetDeadline(deadline)
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("falha na conexão SMTP")
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err = client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("falha TLS no SMTP")
		}
	} else if host != "localhost" && host != "127.0.0.1" && host != "::1" {
		return fmt.Errorf("SMTP remoto exige STARTTLS")
	}
	if s.Username != "" {
		if err = client.Auth(smtp.PlainAuth("", s.Username, s.Password, host)); err != nil {
			return fmt.Errorf("autenticação SMTP recusada")
		}
	}
	if err = client.Mail(from.Address); err != nil {
		return fmt.Errorf("remetente recusado pelo SMTP")
	}
	if err = client.Rcpt(to.Address); err != nil {
		return fmt.Errorf("destinatário recusado pelo SMTP")
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("não foi possível iniciar mensagem SMTP")
	}
	boundary := "feedbacko-alternative"
	encode := func(s string) string {
		raw := base64.StdEncoding.EncodeToString([]byte(s))
		var lines []string
		for len(raw) > 76 {
			lines = append(lines, raw[:76])
			raw = raw[76:]
		}
		return strings.Join(append(lines, raw), "\r\n")
	}
	body := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%q\r\n\r\n--%s\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n%s\r\n--%s\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n%s\r\n--%s--\r\n", from.String(), to.String(), mime.QEncoding.Encode("UTF-8", msg.Subject), boundary, boundary, encode(msg.Text), boundary, encode(msg.HTML), boundary)
	if _, err = writer.Write([]byte(body)); err != nil {
		return fmt.Errorf("falha ao escrever mensagem SMTP")
	}
	if err = writer.Close(); err != nil {
		return fmt.Errorf("SMTP não confirmou mensagem")
	}
	return client.Quit()
}
