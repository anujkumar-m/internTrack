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
	ListOfferedUnassigned() ([]models.Internship, error)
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
	if count > 0 {
		return true, nil
	}

	var internCount int64
	err = r.db.Model(&models.Internship{}).
		Where("mentor_user_id = ? AND student_id = ? AND status = ?", mentorID, studentID, models.RecordStatusActive).
		Count(&internCount).Error
	if err != nil {
		return false, err
	}
	if internCount > 0 {
		return true, nil
	}

	var tempCount int64
	err = r.db.Model(&models.TemporaryMentorRequest{}).
		Where("temporary_mentor_id = ? AND student_id = ? AND request_status = ? AND status = ? AND CURDATE() BETWEEN start_date AND end_date",
			mentorID, studentID, models.TempRequestApproved, models.RecordStatusActive).
		Count(&tempCount).Error
	if err != nil {
		return false, err
	}
	return tempCount > 0, nil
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
		Where("users.status = ?", models.RecordStatusActive).
		Where(`(
			EXISTS (SELECT 1 FROM mentor_mappings mm WHERE mm.student_id = users.id AND mm.mentor_id = ? AND mm.status = ?)
			OR EXISTS (SELECT 1 FROM temporary_mentor_requests tmr WHERE tmr.student_id = users.id AND tmr.temporary_mentor_id = ? AND tmr.request_status = ? AND tmr.status = ? AND CURDATE() BETWEEN tmr.start_date AND tmr.end_date)
		)`, mentorID, models.RecordStatusActive, mentorID, models.TempRequestApproved, models.RecordStatusActive)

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

func (r *gormMentorMappingRepository) ListOfferedUnassigned() ([]models.Internship, error) {
	var internships []models.Internship
	err := r.db.Preload("Student").Preload("Company").
		Where("internships.status = ?", models.RecordStatusActive).
		Where("((internships.lifecycle_status = ? AND internships.offer_approval_status = ?) OR internships.lifecycle_status = ?)",
			models.LifecycleOffered, models.OfferApprovalApproved, models.LifecycleJoined).
		Where("internships.mentor_user_id IS NULL").
		Order("internships.offered_at DESC, internships.updated_at DESC").
		Find(&internships).Error
	return internships, err
}
