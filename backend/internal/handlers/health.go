package handlers

import (
	"context"
	"net/http"
	"time"

	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// HealthHandler handles health check requests.
type HealthHandler struct {
	db *gorm.DB
}

// NewHealthHandler creates a HealthHandler with the given database handle.
func NewHealthHandler(db *gorm.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

// Check verifies server readiness and database connectivity.
func (h *HealthHandler) Check(c *gin.Context) {
	dbStatus := "connected"
	if h.db != nil {
		sqlDB, err := h.db.DB()
		if err != nil {
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Database handle unavailable", "DB_UNAVAILABLE")
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Database ping failed", "DB_UNAVAILABLE")
			return
		}
	} else {
		dbStatus = "unconfigured"
	}

	utils.HealthOK(c, gin.H{
		"status":   "ok",
		"database": dbStatus,
	})
}
