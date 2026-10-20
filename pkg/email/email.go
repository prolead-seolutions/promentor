package email

import (
	"fmt"
	"net/smtp"
	"strings"

	"time"

	"promentor/pkg/config"
	"promentor/pkg/logger"
	"promentor/pkg/telemetry"

	"go.uber.org/zap"
)

var mailBreaker = telemetry.NewCircuitBreaker(5, 1*time.Minute)

type Mailer interface {
	SendEmail(to, subject, body string) error
	SendVerificationEmail(to, token string) error
	SendPasswordResetEmail(to, token string) error
	SendSessionReminder(to, sessionDetails string) error
	SendNotificationEmail(to, subject, message string) error
}

type smtpMailer struct {
	host     string
	port     string
	username string
	password string
	from     string
}

// NewMailer returns a real SMTP mailer or fallback logger mailer based on config.
func NewMailer() Mailer {
	return &smtpMailer{
		host:     config.Get("SMTP_HOST", ""),
		port:     config.Get("SMTP_PORT", "587"),
		username: config.Get("SMTP_USER", ""),
		password: config.Get("SMTP_PASS", ""),
		from:     config.Get("SMTP_FROM", "noreply@promentor.com"),
	}
}

func (m *smtpMailer) SendEmail(to, subject, body string) error {
	if m.host == "" || m.username == "" {
		// Log email in local dev/testing
		logger.Log.Info("📧 [EMAIL DISPATCHED]",
			zap.String("to", to),
			zap.String("subject", subject),
			zap.String("body", body),
		)
		return nil
	}

	auth := smtp.PlainAuth("", m.username, m.password, m.host)
	msg := fmt.Appendf(nil, "From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		m.from, to, subject, body)

	addr := fmt.Sprintf("%s:%s", m.host, m.port)
	return mailBreaker.Execute(func() error {
		return smtp.SendMail(addr, auth, m.from, []string{to}, msg)
	})
}

func (m *smtpMailer) SendVerificationEmail(to, token string) error {
	baseURL := config.Get("APP_BASE_URL", "https://app.promentor.com")
	verifyURL := fmt.Sprintf("%s/verify-email?token=%s", baseURL, token)
	subject := "Verify your ProMentor Account"
	body := fmt.Sprintf(`<h2>Welcome to ProMentor!</h2><p>Please confirm your email by clicking the link below:</p><p><a href="%s">%s</a></p>`, verifyURL, verifyURL)
	return m.SendEmail(to, subject, body)
}

func (m *smtpMailer) SendPasswordResetEmail(to, token string) error {
	baseURL := config.Get("APP_BASE_URL", "https://app.promentor.com")
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", baseURL, token)
	subject := "Reset your ProMentor Password"
	body := fmt.Sprintf(`<h2>Password Reset Request</h2><p>Click the link below to reset your password (valid for 1 hour):</p><p><a href="%s">%s</a></p>`, resetURL, resetURL)
	return m.SendEmail(to, subject, body)
}

func (m *smtpMailer) SendSessionReminder(to, sessionDetails string) error {
	subject := "Reminder: Upcoming Mentorship Session"
	body := fmt.Sprintf(`<h2>Upcoming Session Reminder</h2><p>%s</p>`, strings.ReplaceAll(sessionDetails, "\n", "<br/>"))
	return m.SendEmail(to, subject, body)
}

func (m *smtpMailer) SendNotificationEmail(to, subject, message string) error {
	body := fmt.Sprintf(`<h2>ProMentor Notification</h2><p>%s</p>`, strings.ReplaceAll(message, "\n", "<br/>"))
	return m.SendEmail(to, subject, body)
}
