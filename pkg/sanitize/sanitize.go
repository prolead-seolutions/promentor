// Package sanitize provides utilities for stripping malicious HTML/JS from user-generated content.
package sanitize

import (
	"html"
	"regexp"
	"strings"
)

var (
	// Paired dangerous tags with body
	pairedTagsRegex = regexp.MustCompile(`(?i)<\s*(script|iframe|object|embed|applet|style|svg)[^>]*>[\s\S]*?<\s*/\s*(script|iframe|object|embed|applet|style|svg)\s*>`)

	// Single / unclosed dangerous tags
	singleTagsRegex = regexp.MustCompile(`(?i)<\s*/?\s*(script|iframe|object|embed|applet|meta|link|style|base|form|svg)[^>]*>`)

	// Inline event handlers like onclick, onerror, onload, onmouseover
	inlineEventRegex = regexp.MustCompile(`(?i)\s+on[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`)

	// Javascript URI scheme in href or src
	javascriptURIRegex = regexp.MustCompile(`(?i)(href|src)\s*=\s*("[^"]*javascript:[^"]*"|'[^']*javascript:[^']*'|javascript:[^\s>]*)`)

	// Data URI schemes for dangerous mime types
	dataURIRegex = regexp.MustCompile(`(?i)(href|src)\s*=\s*("[^"]*data:text/html[^"]*"|'[^']*data:text/html[^']*'|data:text/html[^\s>]*)`)
)

// HTML sanitizes an HTML/Markdown input string, removing dangerous tags and XSS vectors.
func HTML(input string) string {
	if strings.TrimSpace(input) == "" {
		return input
	}

	sanitized := input
	// Strip paired dangerous tags and their contents
	sanitized = pairedTagsRegex.ReplaceAllString(sanitized, "")

	// Strip remaining single/unclosed dangerous tags
	sanitized = singleTagsRegex.ReplaceAllString(sanitized, "")

	// Strip inline on* event handlers
	sanitized = inlineEventRegex.ReplaceAllString(sanitized, "")

	// Neutralize javascript: and data:text/html URIs
	sanitized = javascriptURIRegex.ReplaceAllString(sanitized, `$1="#"`)
	sanitized = dataURIRegex.ReplaceAllString(sanitized, `$1="#"`)

	return sanitized
}

// PlainText escapes all HTML special characters, converting it strictly to safe text.
func PlainText(input string) string {
	return html.EscapeString(strings.TrimSpace(input))
}

var (
	// Off-platform payment / circumvention keywords & domains
	offPlatformPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(paypal\.me|venmo\.com|cash\.app|zelle|crypto|bitcoin|usdt|eth\s+wallet)`),
		regexp.MustCompile(`(?i)(pay\s+(me\s+)?(offline|outside|directly|cash)|wire\s+transfer|bank\s+transfer\s+to)`),
		regexp.MustCompile(`(?i)(reach\s+me\s+on\s+telegram|t\.me\/|wa\.me\/|whatsapp\s*:\s*\+?\d+)`),
	}

	// PII Patterns: Credit Cards & SSN
	creditCardRegex = regexp.MustCompile(`\b(?:\d{4}[-\s]?){3}\d{4}\b`)
	ssnRegex        = regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)
	phoneRegex      = regexp.MustCompile(`\b(?:\+?\d{1,3}[-.\s]?)?\(?\d{3}\)?[-.\s]?\d{3}[-.\s]?\d{4}\b`)
)

// DetectOffPlatformSolicitation scans a message for off-platform payment attempts and circumvention links.
// Returns true if solicitation is detected along with reasons.
func DetectOffPlatformSolicitation(input string) (bool, []string) {
	var reasons []string
	for _, pattern := range offPlatformPatterns {
		if matches := pattern.FindAllString(input, -1); len(matches) > 0 {
			reasons = append(reasons, matches...)
		}
	}
	return len(reasons) > 0, reasons
}

// MaskPII sanitizes text by redacting sensitive payment information, SSNs, and direct phone numbers.
func MaskPII(input string) string {
	if strings.TrimSpace(input) == "" {
		return input
	}
	sanitized := creditCardRegex.ReplaceAllString(input, "[CARD-REDACTED]")
	sanitized = ssnRegex.ReplaceAllString(sanitized, "[SSN-REDACTED]")
	sanitized = phoneRegex.ReplaceAllString(sanitized, "[PHONE-REDACTED]")
	return sanitized
}


