package email

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"os"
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
	VerifyConnection() error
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

type loginAuth struct {
	username, password string
}

func newLoginAuth(username, password string) smtp.Auth {
	return &loginAuth{username, password}
}

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", []byte(a.username), nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if more {
		switch strings.ToLower(string(fromServer)) {
		case "username:", "username":
			return []byte(a.username), nil
		case "password:", "password":
			return []byte(a.password), nil
		default:
			return nil, fmt.Errorf("unknown challenge: %s", string(fromServer))
		}
	}
	return nil, nil
}

func (m *smtpMailer) dialClient(timeout time.Duration) (*smtp.Client, error) {
	if m.host == "" {
		return nil, fmt.Errorf("SMTP_HOST is not configured")
	}

	addr := net.JoinHostPort(m.host, m.port)
	tlsConfig := &tls.Config{
		ServerName: m.host,
	}

	if m.port == "465" {
		conn, err := tls.DialWithDialer(&net.Dialer{Timeout: timeout}, "tcp", addr, tlsConfig)
		if err != nil {
			return nil, fmt.Errorf("TLS dial to %s failed: %w", addr, err)
		}
		client, err := smtp.NewClient(conn, m.host)
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("SMTP client initialization failed: %w", err)
		}
		return client, nil
	}

	// Try plain TCP connection first (standard for 587/25 with optional STARTTLS)
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err == nil {
		client, clientErr := smtp.NewClient(conn, m.host)
		if clientErr == nil {
			if ok, _ := client.Extension("STARTTLS"); ok {
				if err := client.StartTLS(tlsConfig); err != nil {
					client.Close()
					return nil, fmt.Errorf("STARTTLS handshake failed: %w", err)
				}
			}
			return client, nil
		}
		conn.Close()
	}

	// Fallback: If plain connection failed (e.g. server expects implicit TLS on this port), try TLS dial
	tlsConn, tlsErr := tls.DialWithDialer(&net.Dialer{Timeout: timeout}, "tcp", addr, tlsConfig)
	if tlsErr == nil {
		client, clientErr := smtp.NewClient(tlsConn, m.host)
		if clientErr == nil {
			return client, nil
		}
		tlsConn.Close()
		return nil, fmt.Errorf("SMTP client initialization failed: %w", clientErr)
	}

	if err != nil {
		return nil, fmt.Errorf("TCP dial to %s failed: %w", addr, err)
	}
	return nil, fmt.Errorf("SMTP connection to %s failed: %w", addr, tlsErr)
}

func (m *smtpMailer) VerifyConnection() error {
	client, err := m.dialClient(10 * time.Second)
	if err != nil {
		return err
	}
	defer client.Close()

	if m.username != "" && m.password != "" {
		auth := smtp.PlainAuth("", m.username, m.password, m.host)
		if err := client.Auth(auth); err != nil {
			if loginErr := client.Auth(newLoginAuth(m.username, m.password)); loginErr != nil {
				return fmt.Errorf("SMTP authentication failed (plain: %v, login: %v)", err, loginErr)
			}
		}
	}

	return client.Quit()
}

func (m *smtpMailer) SendEmail(to, subject, body string) error {
	if m.host == "" {
		logger.Log.Info("📧 [EMAIL DISPATCHED (LOCAL LOGGING)]",
			zap.String("to", to),
			zap.String("subject", subject),
			zap.String("body", body),
		)
		return nil
	}

	addr := net.JoinHostPort(m.host, m.port)
	fromAddress := m.from
	fromDisplayName := "ProMentor"
	if strings.Contains(fromAddress, "<") && strings.Contains(fromAddress, ">") {
		// Already contains display name
	} else {
		fromAddress = fmt.Sprintf("%s <%s>", fromDisplayName, m.from)
	}

	dateHeader := time.Now().UTC().Format(time.RFC1123Z)
	msgID := fmt.Sprintf("<%d.%d@%s>", time.Now().UnixNano(), os.Getpid(), m.host)

	header := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n",
		fromAddress, to, subject, dateHeader, msgID)

	msg := []byte(header + body)

	err := mailBreaker.Execute(func() error {
		client, err := m.dialClient(15 * time.Second)
		if err != nil {
			logger.Log.Error("SMTP client connect failed", zap.Error(err), zap.String("addr", addr))
			return err
		}
		defer client.Close()

		if m.username != "" && m.password != "" {
			auth := smtp.PlainAuth("", m.username, m.password, m.host)
			if err := client.Auth(auth); err != nil {
				if loginErr := client.Auth(newLoginAuth(m.username, m.password)); loginErr != nil {
					logger.Log.Error("SMTP authentication failed", zap.Error(err), zap.Error(loginErr))
					return fmt.Errorf("smtp auth rejected (plain: %v, login: %v)", err, loginErr)
				}
			}
		}

		envelopeFrom := m.from
		if start := strings.Index(m.from, "<"); start != -1 {
			if end := strings.Index(m.from, ">"); end > start {
				envelopeFrom = m.from[start+1 : end]
			}
		}

		if err := client.Mail(envelopeFrom); err != nil {
			logger.Log.Error("SMTP MAIL FROM rejected", zap.Error(err), zap.String("from", envelopeFrom))
			return fmt.Errorf("smtp mail from failed: %w", err)
		}

		if err := client.Rcpt(to); err != nil {
			logger.Log.Error("SMTP RCPT TO rejected", zap.Error(err), zap.String("to", to))
			return fmt.Errorf("smtp rcpt to failed: %w", err)
		}

		w, err := client.Data()
		if err != nil {
			logger.Log.Error("SMTP DATA command rejected", zap.Error(err))
			return fmt.Errorf("smtp data command failed: %w", err)
		}

		if _, err := w.Write(msg); err != nil {
			logger.Log.Error("SMTP write data failed", zap.Error(err))
			return fmt.Errorf("smtp write data failed: %w", err)
		}

		if err := w.Close(); err != nil {
			logger.Log.Error("SMTP data close rejected", zap.Error(err))
			return fmt.Errorf("smtp data close failed: %w", err)
		}

		logger.Log.Info("📧 [SMTP EMAIL DELIVERED]",
			zap.String("to", to),
			zap.String("subject", subject),
			zap.String("server", addr),
		)

		return client.Quit()
	})

	if err != nil {
		if config.Get("APP_ENV", "development") != "production" {
			logger.Log.Warn("SMTP dispatch failed in development; falling back to local email logger",
				zap.Error(err),
				zap.String("to", to),
				zap.String("subject", subject),
			)
			logger.Log.Info("📧 [EMAIL DISPATCHED (LOCAL FALLBACK)]",
				zap.String("to", to),
				zap.String("subject", subject),
				zap.String("body", body),
			)
			return nil
		}
		return err
	}

	return nil
}

func wrapBrandedTemplate(title, preheader, contentHTML, ctaText, ctaURL string) string {
	buttonHTML := ""
	if ctaText != "" && ctaURL != "" {
		buttonHTML = fmt.Sprintf(`
		<div style="margin: 32px 0 24px 0;">
			<a href="%s" style="background-color: #16224A; color: #FFFFFF; text-decoration: none; padding: 14px 28px; font-weight: 700; font-size: 13px; letter-spacing: 0.12em; text-transform: uppercase; display: inline-block; border: 1px solid #16224A;">
				%s
			</a>
		</div>
		<p style="font-size: 12px; color: #6A7080; margin-top: 16px; word-break: break-all;">
			If button does not work, copy and paste this URL into your browser:<br/>
			<a href="%s" style="color: #3860A8;">%s</a>
		</p>
		`, ctaURL, ctaText, ctaURL, ctaURL)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>%s</title>
</head>
<body style="margin: 0; padding: 0; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; background-color: #F7F5F0; color: #14161C; line-height: 1.6;">
	<div style="display: none; max-height: 0px; overflow: hidden;">%s</div>
	<table width="100%%" border="0" cellspacing="0" cellpadding="0" style="background-color: #F7F5F0; padding: 40px 15px;">
		<tr>
			<td align="center">
				<table width="100%%" border="0" cellspacing="0" cellpadding="0" style="max-width: 580px; background-color: #FFFFFF; border: 1px solid #E6E4DD;">
					<!-- Brand Top Bar -->
					<tr>
						<td style="background-color: #16224A; padding: 24px 32px; border-bottom: 3px solid #F8C040;">
							<table width="100%%" border="0" cellspacing="0" cellpadding="0">
								<tr>
									<td>
										<span style="font-size: 22px; font-weight: 900; letter-spacing: -0.03em; color: #FFFFFF; text-transform: uppercase;">
											PRO<span style="color: #F8C040;">MENTOR</span>
										</span>
									</td>
									<td align="right">
										<span style="font-size: 10px; font-weight: 700; letter-spacing: 0.18em; color: #9FACD0; text-transform: uppercase;">
											EXECUTIVE MENTORSHIP
										</span>
									</td>
								</tr>
							</table>
						</td>
					</tr>
					<!-- Content Body -->
					<tr>
						<td style="padding: 36px 32px 32px 32px;">
							<h1 style="font-size: 22px; font-weight: 800; color: #16224A; margin-top: 0; margin-bottom: 20px; letter-spacing: -0.02em;">
								%s
							</h1>
							<div style="font-size: 14.5px; color: #3E434E; line-height: 1.65;">
								%s
							</div>
							%s
						</td>
					</tr>
					<!-- Footer -->
					<tr>
						<td style="background-color: #F7F5F0; padding: 24px 32px; border-top: 1px solid #E6E4DD; font-size: 11.5px; color: #6A7080;">
							<p style="margin: 0 0 6px 0;">This email was sent from an automated notification address associated with your ProMentor account.</p>
							<p style="margin: 0;">&copy; %d ProMentor Inc. &middot; San Francisco, CA &middot; All rights reserved.</p>
						</td>
					</tr>
				</table>
			</td>
		</tr>
	</table>
</body>
</html>`, title, preheader, title, contentHTML, buttonHTML, time.Now().Year())
}

func (m *smtpMailer) SendVerificationEmail(to, token string) error {
	baseURL := config.Get("APP_BASE_URL", "http://localhost:4200")
	verifyURL := fmt.Sprintf("%s/verify-email?token=%s", baseURL, token)
	subject := "Verify your ProMentor Account"

	contentHTML := `
	<p>Welcome to <strong>ProMentor</strong>. You are one step away from connecting with vetted executive engineering leaders and Silicon Valley practitioners.</p>
	<p>Please confirm your email address by clicking the verification button below to activate your account and start scheduling sessions.</p>
	`

	body := wrapBrandedTemplate(
		"Confirm your email address",
		"Please verify your email address to access your ProMentor account.",
		contentHTML,
		"Verify My Account",
		verifyURL,
	)

	return m.SendEmail(to, subject, body)
}

func (m *smtpMailer) SendPasswordResetEmail(to, token string) error {
	baseURL := config.Get("APP_BASE_URL", "http://localhost:4200")
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", baseURL, token)
	subject := "Reset your ProMentor Password"

	contentHTML := `
	<p>We received a request to reset the password for your ProMentor account.</p>
	<p>Click the button below to choose a new password. This reset link is single-use and will expire in <strong>1 hour</strong> for your security.</p>
	<p style="color: #6A7080; font-size: 13px;">If you did not request a password reset, you can safely ignore this email — your account remains completely secure.</p>
	`

	body := wrapBrandedTemplate(
		"Reset Your Password",
		"Password reset instructions for your ProMentor account.",
		contentHTML,
		"Reset Password",
		resetURL,
	)

	return m.SendEmail(to, subject, body)
}

func (m *smtpMailer) SendSessionReminder(to, sessionDetails string) error {
	subject := "Upcoming Mentorship Session Reminder"
	baseURL := config.Get("APP_BASE_URL", "http://localhost:4200")
	sessionsURL := fmt.Sprintf("%s/sessions", baseURL)

	contentHTML := fmt.Sprintf(`
	<p>This is a reminder for your upcoming 1:1 mentorship session on ProMentor:</p>
	<div style="background-color: #EDF2FA; border-left: 3px solid #3860A8; padding: 16px; margin: 20px 0; font-family: monospace; font-size: 13px; color: #16224A; line-height: 1.6;">
		%s
	</div>
	<p>Tip: Review your shared agenda and test your camera and microphone in the Session Room a few minutes before start time.</p>
	`, strings.ReplaceAll(sessionDetails, "\n", "<br/>"))

	body := wrapBrandedTemplate(
		"Upcoming Session Reminder",
		"Reminder: Your upcoming mentorship session starts soon.",
		contentHTML,
		"Enter Session Room",
		sessionsURL,
	)

	return m.SendEmail(to, subject, body)
}

func (m *smtpMailer) SendNotificationEmail(to, subject, message string) error {
	baseURL := config.Get("APP_BASE_URL", "http://localhost:4200")

	contentHTML := fmt.Sprintf(`
	<div style="font-size: 14.5px; color: #14161C; margin: 16px 0;">
		%s
	</div>
	`, strings.ReplaceAll(message, "\n", "<br/>"))

	body := wrapBrandedTemplate(
		subject,
		subject,
		contentHTML,
		"View in ProMentor",
		baseURL,
	)

	return m.SendEmail(to, subject, body)
}
