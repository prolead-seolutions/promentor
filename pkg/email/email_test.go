package email

import (
	"os"
	"testing"
)

func TestNewMailer(t *testing.T) {
	os.Setenv("SMTP_HOST", "mail.example.com")
	os.Setenv("SMTP_PORT", "587")
	os.Setenv("SMTP_USER", "user@example.com")
	os.Setenv("SMTP_PASS", "secret")
	os.Setenv("SMTP_FROM", "test@example.com")

	m := NewMailer()
	if m == nil {
		t.Fatal("expected mailer to be non-nil")
	}

	sm, ok := m.(*smtpMailer)
	if !ok {
		t.Fatal("expected mailer to be *smtpMailer")
	}

	if sm.host != "mail.example.com" {
		t.Errorf("expected host mail.example.com, got %s", sm.host)
	}
	if sm.port != "587" {
		t.Errorf("expected port 587, got %s", sm.port)
	}
}

func TestLocalFallbackWhenHostEmpty(t *testing.T) {
	os.Unsetenv("SMTP_HOST")
	m := &smtpMailer{
		host: "",
	}

	err := m.SendEmail("test@example.com", "Test Subject", "<p>Hello</p>")
	if err != nil {
		t.Errorf("expected nil error on empty host fallback, got %v", err)
	}
}

func TestWrapBrandedTemplate(t *testing.T) {
	html := wrapBrandedTemplate(
		"Test Title",
		"Test Preheader",
		"<p>Main Content</p>",
		"Click Me",
		"https://example.com/click",
	)

	if html == "" {
		t.Fatal("expected non-empty HTML template")
	}

	if !contains(html, "PRO") || !contains(html, "MENTOR") {
		t.Error("expected ProMentor brand header in email template")
	}

	if !contains(html, "Click Me") {
		t.Error("expected CTA text in email template")
	}

	if !contains(html, "https://example.com/click") {
		t.Error("expected CTA URL in email template")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && stringContains(s, substr))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
