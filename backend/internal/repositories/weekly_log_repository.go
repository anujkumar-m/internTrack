package repositories

import (
	"errors"
	"strings"

	"interntrack-backend/internal/models"

	"gorm.io/gorm"
)

var (
	ErrWeeklyLogNotFound  = errors.New("weekly log not found")
	ErrDuplicateWeeklyLog = errors.New("a weekly log for this internship and week already exists")
	ErrLogAlreadyReviewed = errors.New("only submitted weekly logs can be reviewed")
)

// WeeklyLogRepository defines persistence operations for weekly progress logs.
type WeeklyLogRepository interface {
	Create(log *models.WeeklyLog) error
	FindByID(id uint64) (*models.WeeklyLog, error)
	FindActiveByInternshipAndWeek(internshipID uint64, weekNo uint) (*models.WeeklyLog, error)
	ListByInternship(internshipID uint64) ([]models.WeeklyLog, error)
	ListPendingByMentor(mentorID uint64) ([]models.WeeklyLog, error)
	ReviewLog(logID uint64, updates map[string]interface{}) (*models.WeeklyLog, error)
	Update(log *models.WeeklyLog) error
}

type gormWeeklyLogRepository struct {
	db *gorm.DB
}

// NewWeeklyLogRepository creates a GORM-backed WeeklyLogRepository.
func NewWeeklyLogRepository(db *gorm.DB) WeeklyLogRepository {
	return &gormWeeklyLogRepository{db: db}
}

func (r *gormWeeklyLogRepository) Create(log *models.WeeklyLog) error {
	err := r.db.Create(log).Error
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "uq_weekly_logs_active_week") {
			return ErrDuplicateWeeklyLog
		}
		return err
	}
	return nil
}

func (r *gormWeeklyLogRepository) FindByID(id uint64) (*models.WeeklyLog, error) {
	var log models.WeeklyLog
	err := r.db.Where("id = ? AND status = ?", id, models.RecordStatusActive).First(&log).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWeeklyLogNotFound
		}
		return nil, err
	}
	return &log, nil
}

func (r *gormWeeklyLogRepository) FindActiveByInternshipAndWeek(internshipID uint64, weekNo uint) (*models.WeeklyLog, error) {
	var log models.WeeklyLog
	err := r.db.Where("internship_id = ? AND week_number = ? AND status = ?", internshipID, weekNo, models.RecordStatusActive).
		First(&log).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWeeklyLogNotFound
		}
		return nil, err
	}
	return &log, nil
}

func (r *gormWeeklyLogRepository) ListByInternship(internshipID uint64) ([]models.WeeklyLog, error) {
	var logs []models.WeeklyLog
	err := r.db.Where("internship_id = ? AND status = ?", internshipID, models.RecordStatusActive).
		Order("week_number ASC").
		Find(&logs).Error
	return logs, err
}

func (r *gormWeeklyLogRepository) ListPendingByMentor(mentorID uint64) ([]models.WeeklyLog, error) {
	var logs []models.WeeklyLog
	err := r.db.Model(&models.WeeklyLog{}).
		Joins("INNER JOIN mentor_mappings ON mentor_mappings.student_id = weekly_logs.student_id").
		Preload("Student").
		Preload("Internship").
		Preload("Internship.Company").
		Where("mentor_mappings.mentor_id = ? AND mentor_mappings.status = ? AND weekly_logs.review_status = ? AND weekly_logs.status = ?",
			mentorID, models.RecordStatusActive, models.LogStatusSubmitted, models.RecordStatusActive).
		Order("weekly_logs.submitted_at ASC").
		Find(&logs).Error
	return logs, err
}

func (r *gormWeeklyLogRepository) ReviewLog(logID uint64, updates map[string]interface{}) (*models.WeeklyLog, error) {
	res := r.db.Model(&models.WeeklyLog{}).
		Where("id = ? AND review_status = ? AND status = ?", logID, models.LogStatusSubmitted, models.RecordStatusActive).
		Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		// Check whether record exists at all or was already reviewed.
		if _, err := r.FindByID(logID); err != nil {
			return nil, err
		}
		return nil, ErrLogAlreadyReviewed
	}
	return r.FindByID(logID)
}

func (r *gormWeeklyLogRepository) Update(log *models.WeeklyLog) error {
	return r.db.Save(log).Error
}
