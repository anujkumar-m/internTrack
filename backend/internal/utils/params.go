package utils

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// ParsePositiveID parses a positive uint64 path parameter and writes a 400 response if missing, zero, or invalid.
func ParsePositiveID(c *gin.Context, paramName string) (uint64, bool) {
	raw := strings.TrimSpace(c.Param(paramName))
	if raw == "" {
		ErrorResponse(c, http.StatusBadRequest, "Missing "+paramName+" parameter", "BAD_REQUEST")
		return 0, false
	}

	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		ErrorResponse(c, http.StatusBadRequest, "Invalid "+paramName+" parameter; must be a positive integer", "BAD_REQUEST")
		return 0, false
	}

	return id, true
}
