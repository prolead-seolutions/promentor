// Package middleware provides HTTP middleware for security, auth, rate limiting, and observability.
package middleware

import "net/http"

// SecurityHeaders applies baseline defense-in-depth HTTP security headers to all responses.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent MIME-sniffing
		w.Header().Set("X-Content-Type-Options", "nosniff")

		// Prevent clickjacking by forbidding embedding in frames
		w.Header().Set("X-Frame-Options", "DENY")

		// Enable browser cross-site scripting filter
		w.Header().Set("X-XSS-Protection", "1; mode=block")

		// Enforce HTTPS transport security
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")

		// Restrict referrer information leakage
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Restrict permissions policy (allow camera/mic for WebRTC session rooms)
		w.Header().Set("Permissions-Policy", "camera=(self), microphone=(self), geolocation=()")

		// Content Security Policy
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' https://js.stripe.com; frame-src https://js.stripe.com; object-src 'none'; base-uri 'self';")

		next.ServeHTTP(w, r)
	})
}
