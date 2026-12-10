// Package mail sends plain-text transactional email over SMTP.
package mail

import (
	"fmt"
	"log/slog"
	"mime"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"a09f/api/internal/config"
)

type Message struct {
	To      string
	Subject string
	Body    string
}

type Sender struct {
	cfg config.SMTP
}

func New(cfg config.SMTP) *Sender { return &Sender{cfg: cfg} }

// Send delivers the message. smtp.SendMail upgrades to STARTTLS when the
// server offers it; credentials are only sent when configured.
func (s *Sender) Send(m Message) error {
	from, err := mail.ParseAddress(s.cfg.From)
	if err != nil {
		return fmt.Errorf("DEFAULT_FROM_EMAIL: %w", err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", from.String())
	fmt.Fprintf(&b, "To: %s\r\n", m.To)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", m.Subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(strings.ReplaceAll(m.Body, "\n", "\r\n"))

	var auth smtp.Auth
	if s.cfg.Username != "" {
		auth = smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	}
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	return smtp.SendMail(addr, auth, from.Address, []string{m.To}, []byte(b.String()))
}

// SendAsync sends in the background so a slow mail server never delays the
// API response. Failures are logged. (A durable job queue comes later.)
func (s *Sender) SendAsync(m Message) {
	go func() {
		if err := s.Send(m); err != nil {
			slog.Error("send email", "to", m.To, "subject", m.Subject, "err", err)
		}
	}()
}
