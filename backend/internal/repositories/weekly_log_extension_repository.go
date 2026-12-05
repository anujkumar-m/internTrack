package repositories

import (
	"errors"

	"interntrack-backend/internal/models"

	"gorm.io/gorm"
)

var ErrExtensionNotFound = errors.New("weekly log extension not found")

// WeeklyLogExtensionRepository defines persistence operations for admin-granted log extensions.
type WeeklyLogExtensionRepository interface {
	Create(ext *models.WeeklyLogExtension) error
	FindLatestActive(internshipID uint64, weekNo uint) (*models.WeeklyLogExtension, error)
	ListActive() ([]models.WeeklyLogExtension, error)
}

type gormWeeklyLogExtensionRepository struct {
	db *gorm.DB
}

// NewWeeklyLogExtensionRepository creates a GORM-backed WeeklyLogExtensionRepository.
func NewWeeklyLogExtensionRepository(db *gorm.DB) WeeklyLogExtensionRepository {
	return &gormWeeklyLogExtensionRepository{db: db}
}

func (r *gormWeeklyLogExtensionRepository) Create(ext *models.WeeklyLogExtension) error {
	return r.db.Create(ext).Error
}

func (r *gormWeeklyLogExtensionRepository) FindLatestActive(internshipID uint64, weekNo uint) (*models.WeeklyLogExtension, error) {
	var ext models.WeeklyLogExtension
	err := r.db.Where("internship_id = ? AND week_number = ? AND status = ?", internshipID, weekNo, models.RecordStatusActive).
		Order("extended_until DESC, id DESC").
		First(&ext).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrExtensionNotFound
		}
		return nil, err
	}
	return &ext, nil
}

func (r *gormWeeklyLogExtensionRepository) ListActive() ([]models.WeeklyLogExtension, error) {
	var items []models.WeeklyLogExtension
	err := r.db.Preload("Student").Preload("Internship").Preload("Internship.Company").
		Where("status = ?", models.RecordStatusActive).
		Order("created_at DESC").
		Find(&items).Error
	return items, err
}
