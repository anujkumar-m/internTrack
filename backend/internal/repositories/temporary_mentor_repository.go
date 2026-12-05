package repositories

import (
	"errors"
	"strings"

	"interntrack-backend/internal/models"

	"gorm.io/gorm"
)

var ErrTempRequestNotFound = errors.New("temporary mentor request not found")

// TemporaryMentorRepository defines persistence operations for temporary mentor requests and allocations.
type TemporaryMentorRepository interface {
	Create(req *models.TemporaryMentorRequest) error
	FindByID(id uint64) (*models.TemporaryMentorRequest, error)
	ListByRequestingMentor(mentorID uint64) ([]models.TemporaryMentorRequest, error)
	ListAllAdmin(statusFilter string) ([]models.TemporaryMentorRequest, error)
	Update(req *models.TemporaryMentorRequest) error
	SoftDelete(id uint64) error
}

type gormTemporaryMentorRepository struct {
	db *gorm.DB
}

// NewTemporaryMentorRepository creates a GORM-backed TemporaryMentorRepository.
func NewTemporaryMentorRepository(db *gorm.DB) TemporaryMentorRepository {
	return &gormTemporaryMentorRepository{db: db}
}

func (r *gormTemporaryMentorRepository) Create(req *models.TemporaryMentorRequest) error {
	return r.db.Create(req).Error
}

func (r *gormTemporaryMentorRepository) FindByID(id uint64) (*models.TemporaryMentorRequest, error) {
	var req models.TemporaryMentorRequest
	err := r.db.Preload("Student").Preload("RequestingMentor").Preload("TemporaryMentor").
		Where("id = ? AND status = ?", id, models.RecordStatusActive).
		First(&req).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTempRequestNotFound
		}
		return nil, err
	}
	return &req, nil
}

func (r *gormTemporaryMentorRepository) ListByRequestingMentor(mentorID uint64) ([]models.TemporaryMentorRequest, error) {
	var items []models.TemporaryMentorRequest
	err := r.db.Preload("Student").Preload("TemporaryMentor").
		Where("requesting_mentor_id = ? AND status = ?", mentorID, models.RecordStatusActive).
		Order("created_at DESC").
		Find(&items).Error
	return items, err
}

func (r *gormTemporaryMentorRepository) ListAllAdmin(statusFilter string) ([]models.TemporaryMentorRequest, error) {
	query := r.db.Preload("Student").Preload("RequestingMentor").Preload("TemporaryMentor").
		Where("status = ?", models.RecordStatusActive)
	if s := strings.TrimSpace(statusFilter); s != "" {
		query = query.Where("request_status = ?", s)
	}
	var items []models.TemporaryMentorRequest
	err := query.Order("created_at DESC").Find(&items).Error
	return items, err
}

func (r *gormTemporaryMentorRepository) Update(req *models.TemporaryMentorRequest) error {
	return r.db.Save(req).Error
}

func (r *gormTemporaryMentorRepository) SoftDelete(id uint64) error {
	return r.db.Model(&models.TemporaryMentorRequest{}).
		Where("id = ? AND status = ?", id, models.RecordStatusActive).
		Update("status", models.RecordStatusDeleted).Error
}
