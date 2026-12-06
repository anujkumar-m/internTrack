package config

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"interntrack-backend/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ConnectDatabase opens a GORM MySQL connection with connection pooling and verifies connectivity.
func ConnectDatabase(cfg *Config) (*gorm.DB, error) {
	gormLogLevel := logger.Warn
	if cfg.AppEnv == "development" {
		gormLogLevel = logger.Info
	}

	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open MySQL connection: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to obtain underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping MySQL database: %w", err)
	}

	if !db.Migrator().HasColumn(&models.Internship{}, "mentor_user_id") {
		if err := db.Migrator().AddColumn(&models.Internship{}, "mentor_user_id"); err != nil {
			return nil, fmt.Errorf("failed to add mentor_user_id column: %w", err)
		}
	}

	// Backfill legacy student-level mentor_mappings onto existing offered/joined/completed internships
	// only when the student does not yet have any internship-level mentor_user_id assigned.
	var legacyMappings []models.MentorMapping
	if err := db.Where("status = ?", models.RecordStatusActive).Find(&legacyMappings).Error; err == nil {
		for _, mm := range legacyMappings {
			var assignedCount int64
			if err := db.Model(&models.Internship{}).
				Where("student_id = ? AND mentor_user_id IS NOT NULL AND status = ?", mm.StudentID, models.RecordStatusActive).
				Count(&assignedCount).Error; err != nil || assignedCount > 0 {
				continue
			}
			db.Model(&models.Internship{}).
				Where("student_id = ? AND mentor_user_id IS NULL AND status = ?", mm.StudentID, models.RecordStatusActive).
				Where("((lifecycle_status = ? AND offer_approval_status = ?) OR lifecycle_status IN ?)",
					models.LifecycleOffered, models.OfferApprovalApproved, []string{models.LifecycleJoined, models.LifecycleCompleted}).
				Order("id ASC").
				Limit(1).
				Update("mentor_user_id", mm.MentorID)
		}
	}

	slog.Info("MySQL database connected",
		"host", cfg.DBHost,
		"port", cfg.DBPort,
		"database", cfg.DBName,
	)

	return db, nil
}
