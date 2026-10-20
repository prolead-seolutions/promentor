package sanitize

import (
	"strings"
	"testing"
)

func TestHTMLSanitization(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains string
		excludes string
	}{
		{
			name:     "Strips script tags",
			input:    "Hello <script>alert('xss')</script> World",
			contains: "Hello  World",
			excludes: "script",
		},
		{
			name:     "Strips iframe tags",
			input:    "Video: <iframe src='http://evil.com'></iframe> Content",
			contains: "Video:  Content",
			excludes: "iframe",
		},
		{
			name:     "Strips onerror inline event handler",
			input:    "<img src='invalid.jpg' onerror='alert(1)'>",
			excludes: "onerror",
		},
		{
			name:     "Neutralizes javascript: URI in links",
			input:    "<a href='javascript:alert(1)'>Click me</a>",
			excludes: "javascript:alert(1)",
		},
		{
			name:     "Preserves safe formatting",
			input:    "<b>Bold text</b> and <i>italic</i>",
			contains: "<b>Bold text</b> and <i>italic</i>",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			output := HTML(tc.input)
			if tc.contains != "" && !strings.Contains(output, tc.contains) {
				t.Errorf("expected output to contain '%s', got: '%s'", tc.contains, output)
			}
			if tc.excludes != "" && strings.Contains(output, tc.excludes) {
				t.Errorf("expected output to NOT contain '%s', got: '%s'", tc.excludes, output)
			}
		})
	}
}

func TestPlainTextSanitization(t *testing.T) {
	input := "<script>alert('test')</script>"
	escaped := PlainText(input)
	if strings.Contains(escaped, "<script>") {
		t.Errorf("expected tags to be escaped, got %s", escaped)
	}
	if !strings.Contains(escaped, "&lt;script&gt;") {
		t.Errorf("expected &lt;script&gt;, got %s", escaped)
	}
}

func TestOffPlatformDetection(t *testing.T) {
	detected, reasons := DetectOffPlatformSolicitation("Hey, send the money via paypal.me/mentor or cash.app")
	if !detected {
		t.Errorf("expected off-platform solicitation to be detected")
	}
	if len(reasons) < 2 {
		t.Errorf("expected multiple reasons, got %v", reasons)
	}

	detectedClean, _ := DetectOffPlatformSolicitation("Let's meet tomorrow at 10 AM on the platform workspace.")
	if detectedClean {
		t.Errorf("expected clean message not to trigger detection")
	}
}

func TestMaskPII(t *testing.T) {
	input := "My credit card is 4532-1234-5678-9010 and my ssn is 123-45-6789."
	masked := MaskPII(input)
	if strings.Contains(masked, "4532-1234-5678-9010") {
		t.Errorf("credit card was not redacted: %s", masked)
	}
	if strings.Contains(masked, "123-45-6789") {
		t.Errorf("ssn was not redacted: %s", masked)
	}
	if !strings.Contains(masked, "[CARD-REDACTED]") || !strings.Contains(masked, "[SSN-REDACTED]") {
		t.Errorf("expected redacted markers in output: %s", masked)
	}
}

