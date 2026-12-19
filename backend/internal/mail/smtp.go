package mail

import (
	"bytes"
	"context"
	"fmt"
	"mime"
	"mime/quotedprintable"
	stdmail "net/mail"
	"net/smtp"
	"time"
)

type smtpMailer struct {
	addr, user, pass, host string
	from                   *stdmail.Address
	fromErr                error
}

// NewSMTP membuat Mailer SMTP. from boleh berbentuk "Nama <alamat>"; auth dipakai hanya jika user diisi.
func NewSMTP(host, port, user, pass, from string) Mailer {
	a, err := stdmail.ParseAddress(from)
	return &smtpMailer{addr: host + ":" + port, host: host, user: user, pass: pass, from: a, fromErr: err}
}

func (s *smtpMailer) Send(ctx context.Context, m Message) error {
	if s.fromErr != nil {
		return fmt.Errorf("mail: alamat pengirim tidak valid: %w", s.fromErr)
	}
	// Parse alamat tujuan mencegah injeksi header lewat CR/LF.
	to, err := stdmail.ParseAddress(m.To)
	if err != nil {
		return fmt.Errorf("mail: alamat tujuan tidak valid: %w", err)
	}
	var body bytes.Buffer
	qp := quotedprintable.NewWriter(&body)
	_, _ = qp.Write([]byte(m.HTML))
	_ = qp.Close()

	var msg bytes.Buffer
	fmt.Fprintf(&msg, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\n"+
		"Content-Type: text/html; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n",
		s.from.String(), to.String(), mime.QEncoding.Encode("utf-8", m.Subject), time.Now().Format(time.RFC1123Z))
	msg.Write(body.Bytes())

	var auth smtp.Auth
	if s.user != "" {
		auth = smtp.PlainAuth("", s.user, s.pass, s.host)
	}
	done := make(chan error, 1) // buffered: goroutine tidak tertahan bila ctx sudah batal
	go func() { done <- smtp.SendMail(s.addr, auth, s.from.Address, []string{to.Address}, msg.Bytes()) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
