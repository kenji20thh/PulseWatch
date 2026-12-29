// Package mailer sends the queued alert emails over SMTP.
package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
)

const maxAttempts = 5

type Config struct {
	Host, Port, Username, Password, From string
}

// Enabled reports whether email is configured.
func (c Config) Enabled() bool { return c.Host != "" && c.From != "" }

// message builds a plain-text email. Line breaks are removed from the subject
// because it contains the monitor name, which users type.
func message(from, to, subject, body string, now time.Time) []byte {
	subject = strings.NewReplacer("\r", " ", "\n", " ").Replace(subject)
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n")
	return []byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s\r\n",
		from, to, mime.QEncoding.Encode("utf-8", subject), now.Format(time.RFC1123Z), body))
}

func send(c Config, to, subject, body string) error {
	from, err := mail.ParseAddress(c.From)
	if err != nil {
		return fmt.Errorf("invalid SMTP_FROM: %w", err)
	}
	rcpt, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("invalid recipient: %w", err)
	}

	tlsCfg := &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(c.Host, c.Port), 10*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	if c.Port == "465" { // TLS from the start
		conn = tls.Client(conn, tlsCfg)
	}
	cl, err := smtp.NewClient(conn, c.Host)
	if err != nil {
		return err
	}
	defer cl.Close()
	if c.Port != "465" {
		if ok, _ := cl.Extension("STARTTLS"); ok {
			if err := cl.StartTLS(tlsCfg); err != nil {
				return err
			}
		}
	}
	if c.Username != "" {
		if err := cl.Auth(smtp.PlainAuth("", c.Username, c.Password, c.Host)); err != nil {
			return err
		}
	}
	if err := cl.Mail(from.Address); err != nil {
		return err
	}
	if err := cl.Rcpt(rcpt.Address); err != nil {
		return err
	}
	w, err := cl.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(message(from.String(), rcpt.String(), subject, body, time.Now())); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	_ = cl.Quit() // the message is already accepted; a failed goodbye must not resend it
	return nil
}

// claimSQL takes one due email and schedules its retry before sending, so two
// API instances never send the same email at the same time.
const claimSQL = `
UPDATE email_notifications SET attempts = attempts + 1,
	next_attempt_at = NOW() + ((attempts + 1) * INTERVAL '2 minutes')
WHERE id = (
	SELECT id FROM email_notifications
	WHERE sent_at IS NULL AND attempts < ? AND next_attempt_at <= NOW()
	ORDER BY id LIMIT 1
	FOR UPDATE SKIP LOCKED
)
RETURNING *`

// Run sends queued emails until ctx is cancelled.
func Run(ctx context.Context, db *gorm.DB, c Config) {
	if !c.Enabled() {
		log.Println("email alerts off: SMTP_HOST or SMTP_FROM is not set")
		return
	}
	log.Printf("email alerts on: %s:%s", c.Host, c.Port)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		var n models.EmailNotification
		if err := db.Raw(claimSQL, maxAttempts).Scan(&n).Error; err != nil {
			log.Printf("mailer: claim failed: %v", err)
			continue
		}
		if n.ID == 0 {
			continue
		}
		update := map[string]any{"sent_at": time.Now(), "last_error": ""}
		if err := send(c, n.Recipient, n.Subject, n.Body); err != nil {
			log.Printf("mailer: email %d failed (attempt %d of %d): %v", n.ID, n.Attempts, maxAttempts, err)
			update = map[string]any{"last_error": err.Error()}
		} else {
			log.Printf("mailer: email %d sent", n.ID)
			if n.Sensitive {
				update["body"] = "(removed after sending)"
			}
		}
		if err := db.Model(&n).Updates(update).Error; err != nil {
			log.Printf("mailer: saving email %d failed: %v", n.ID, err)
		}
	}
}
