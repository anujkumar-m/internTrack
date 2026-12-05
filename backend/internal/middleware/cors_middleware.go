package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func isOriginAllowed(origin string, allowed []string) bool {
	if origin == "" {
		return false
	}
	normalizedOrigin := strings.TrimRight(origin, "/")
	for _, entry := range allowed {
		if entry == "*" || normalizedOrigin == entry {
			return true
		}
		if strings.HasPrefix(entry, "https://*.") && strings.HasPrefix(normalizedOrigin, "https://") {
			suffix := strings.TrimPrefix(entry, "https://*")
			if strings.HasSuffix(normalizedOrigin, suffix) {
				return true
			}
		}
	}
	return false
}

// SecurityAndCORSMiddleware adds baseline security headers and handles CORS for the React frontend.
// Supports a comma-separated list of origins in CORS_ORIGIN (e.g. "https://app.vercel.app,http://localhost:3000").
func SecurityAndCORSMiddleware(allowedOrigin string) gin.HandlerFunc {
	if strings.TrimSpace(allowedOrigin) == "" {
		allowedOrigin = "http://localhost:3000"
	}

	var allowedList []string
	for _, part := range strings.Split(allowedOrigin, ",") {
		trimmed := strings.TrimRight(strings.TrimSpace(part), "/")
		if trimmed != "" {
			allowedList = append(allowedList, trimmed)
		}
	}

	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		origin := c.GetHeader("Origin")
		if isOriginAllowed(origin, allowedList) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
