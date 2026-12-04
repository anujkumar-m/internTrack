package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse represents the standard JSON response envelope.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// SuccessResponse writes a standardized success JSON response.
func SuccessResponse(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// ErrorResponse writes a standardized error JSON response.
func ErrorResponse(c *gin.Context, statusCode int, message string, errorCode string) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Message: message,
		Error:   errorCode,
	})
}

// HealthOK writes the standard health check response.
func HealthOK(c *gin.Context, data interface{}) {
	SuccessResponse(c, http.StatusOK, "Service is healthy", data)
}
