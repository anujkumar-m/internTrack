package repositories

import (
	"errors"
	"strings"

	"interntrack-backend/internal/models"

	"gorm.io/gorm"
)

var (
	ErrMappingNotFound        = errors.New("mentor mapping not found")
	ErrDuplicateActiveMapping = errors.New("this student already has an active mentor assignment")
)

// MentorMappingRepository defines persistence operations for mentor-student assignments.
type MentorMappingRepository interface {
	IsMentorAssignedToStudent(mentorID, studentID uint64) (bool, error)
	ListActive(page, pageSize int) ([]models.MentorMapping, int64, error)
	FindByID(id uint64) (*models.MentorMapping, error)
	FindActiveByStudent(studentID uint64) (*models.MentorMapping, error)
	Create(mapping *models.MentorMapping) error
	Update(mapping *models.MentorMapping) error
	SoftDelete(id uint64) error
	ListAssignedStudents(mentorID uint64, search string, page, pageSize int) ([]models.User, int64, error)
}

type gormMentorMappingRepository struct {
	db *gorm.DB
}

// NewMentorMappingRepository creates a GORM-backed MentorMappingRepository.
func NewMentorMappingRepository(db *gorm.DB) MentorMappingRepository {
	return &gormMentorMappingRepository{db: db}
}

func (r *gormMentorMappingRepository) IsMentorAssignedToStudent(mentorID, studentID uint64) (bool, error) {
	var count int64
	err := r.db.Model(&models.MentorMapping{}).
		Where("mentor_id = ? AND student_id = ? AND status = ?", mentorID, studentID, models.RecordStatusActive).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *gormMentorMappingRepository) ListActive(page, pageSize int) ([]models.MentorMapping, int64, error) {
	query := r.db.Model(&models.MentorMapping{}).Where("status = ?", models.RecordStatusActive)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var mappings []models.MentorMapping
	err := query.Preload("Mentor").Preload("Student").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&mappings).Error
	return mappings, total, err
}

func (r *gormMentorMappingRepository) FindByID(id uint64) (*models.MentorMapping, error) {
	var mapping models.MentorMapping
	err := r.db.Preload("Mentor").Preload("Student").
		Where("id = ? AND status = ?", id, models.RecordStatusActive).
		First(&mapping).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMappingNotFound
		}
		return nil, err
	}
	return &mapping, nil
}

func (r *gormMentorMappingRepository) FindActiveByStudent(studentID uint64) (*models.MentorMapping, error) {
	var mapping models.MentorMapping
	err := r.db.Where("student_id = ? AND status = ?", studentID, models.RecordStatusActive).
		First(&mapping).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMappingNotFound
		}
		return nil, err
	}
	return &mapping, nil
}

func (r *gormMentorMappingRepository) Create(mapping *models.MentorMapping) error {
	err := r.db.Create(mapping).Error
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "uq_mentor_mappings_active_student") {
			return ErrDuplicateActiveMapping
		}
		return err
	}
	return nil
}

func (r *gormMentorMappingRepository) Update(mapping *models.MentorMapping) error {
	err := r.db.Save(mapping).Error
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "uq_mentor_mappings_active_student") {
			return ErrDuplicateActiveMapping
		}
		return err
	}
	return nil
}

func (r *gormMentorMappingRepository) SoftDelete(id uint64) error {
	return r.db.Model(&models.MentorMapping{}).
		Where("id = ? AND status = ?", id, models.RecordStatusActive).
		Update("status", models.RecordStatusDeleted).Error
}

func (r *gormMentorMappingRepository) ListAssignedStudents(mentorID uint64, search string, page, pageSize int) ([]models.User, int64, error) {
	query := r.db.Model(&models.User{}).
		Joins("INNER JOIN mentor_mappings ON mentor_mappings.student_id = users.id").
		Where("mentor_mappings.mentor_id = ? AND mentor_mappings.status = ? AND users.status = ?",
			mentorID, models.RecordStatusActive, models.RecordStatusActive)

	if s := strings.TrimSpace(search); s != "" {
		like := "%" + s + "%"
		query = query.Where("(users.name LIKE ? OR users.email LIKE ? OR users.roll_number LIKE ?)", like, like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var students []models.User
	err := query.Order("users.name ASC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&students).Error
	return students, total, err
}
