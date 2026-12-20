package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	stdmail "net/mail"
	"net/smtp"
	"time"
)

// sendTimeout membatasi seluruh pengiriman (dial sampai QUIT) agar request pemanggil tidak tertahan.
const sendTimeout = 3 * time.Second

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
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	return s.deliver(ctx, auth, to.Address, msg.Bytes())
}

// deliver menjalankan dialog SMTP secara sinkron. Koneksi ditutup saat ctx selesai, sehingga
// panggilan yang macet pada server yang diam tidak meninggalkan goroutine.
func (s *smtpMailer) deliver(ctx context.Context, auth smtp.Auth, to string, msg []byte) error {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	defer conn.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	c, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return err
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: s.host}); err != nil {
			return err
		}
	}
	if auth != nil {
		if err := c.Auth(auth); err != nil {
			return err
		}
	}
	if err := c.Mail(s.from.Address); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}
