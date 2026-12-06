package middleware

import (
	"os"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders adds security-related HTTP headers to every response.
func SecurityHeaders() gin.HandlerFunc {
	isProduction := os.Getenv("APP_ENV") == "production"

	return func(c *gin.Context) {
		// Prevent MIME type sniffing
		c.Header("X-Content-Type-Options", "nosniff")

		// Prevent clickjacking
		c.Header("X-Frame-Options", "DENY")

		// Control referrer information
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// Prevent XSS reflection attacks (legacy browsers)
		c.Header("X-XSS-Protection", "1; mode=block")

		// Content Security Policy — only allow resources from same origin
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self'")

		// Permissions Policy — restrict browser features
		c.Header("Permissions-Policy", "geolocation=(), camera=(), microphone=()")

		// HSTS — only in production with HTTPS
		if isProduction {
			c.Header("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
		}

		c.Next()
	}
}
