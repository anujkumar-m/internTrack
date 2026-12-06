package repositories

import (
	"errors"
	"strings"

	"interntrack-backend/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInternshipNotFound = errors.New("internship not found")
	ErrTransitionConflict = errors.New("internship status was modified concurrently; please refresh and try again")
)

// InternshipFilter defines query parameters for listing internships.
type InternshipFilter struct {
	Search          string
	LifecycleStatus string
	CompanyID       uint64
	StudentID       uint64
	MentorID        uint64
	StartDateFrom   string
	EndDateTo       string
	SortBy          string
	SortOrder       string
	Page            int
	PageSize        int
}

// InternshipRepository defines persistence operations for internships.
type InternshipRepository interface {
	Create(internship *models.Internship) error
	FindByID(id uint64) (*models.Internship, error)
	ListByStudent(studentID uint64, filter InternshipFilter) ([]models.Internship, int64, error)
	ListAllAdmin(filter InternshipFilter) ([]models.Internship, int64, error)
	Update(internship *models.Internship) error
	AssignMentor(internshipID, mentorID uint64) error
	SoftDelete(id uint64) error
	TransitionLifecycle(id uint64, expectedStatus string, updates map[string]interface{}) (*models.Internship, error)
	ReviewOffer(id uint64, updates map[string]interface{}) (*models.Internship, error)
	HasReachedOfferedStatus(studentID uint64) (bool, error)
}

type gormInternshipRepository struct {
	db *gorm.DB
}

// NewInternshipRepository creates a GORM-backed InternshipRepository.
func NewInternshipRepository(db *gorm.DB) InternshipRepository {
	return &gormInternshipRepository{db: db}
}

func (r *gormInternshipRepository) Create(internship *models.Internship) error {
	return r.db.Create(internship).Error
}

func (r *gormInternshipRepository) FindByID(id uint64) (*models.Internship, error) {
	var internship models.Internship
	err := r.db.Preload("Company").
		Where("id = ? AND status = ?", id, models.RecordStatusActive).
		First(&internship).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInternshipNotFound
		}
		return nil, err
	}
	r.attachAssignedMentors([]*models.Internship{&internship})
	return &internship, nil
}

func (r *gormInternshipRepository) ListByStudent(studentID uint64, filter InternshipFilter) ([]models.Internship, int64, error) {
	query := r.db.Model(&models.Internship{}).
		Joins("LEFT JOIN companies ON companies.id = internships.company_id").
		Where("internships.student_id = ? AND internships.status = ?", studentID, models.RecordStatusActive)

	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		query = query.Where("(internships.role LIKE ? OR companies.name LIKE ?)", like, like)
	}
	if status := strings.TrimSpace(filter.LifecycleStatus); status != "" {
		query = query.Where("internships.lifecycle_status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Whitelist sort columns to prevent SQL injection.
	allowedSortCols := map[string]string{
		"created_at":       "internships.created_at",
		"updated_at":       "internships.updated_at",
		"start_date":       "internships.start_date",
		"end_date":         "internships.end_date",
		"lifecycle_status": "internships.lifecycle_status",
	}
	sortCol, ok := allowedSortCols[filter.SortBy]
	if !ok {
		sortCol = "internships.updated_at"
	}
	sortOrder := "DESC"
	if strings.EqualFold(filter.SortOrder, "asc") {
		sortOrder = "ASC"
	}

	var internships []models.Internship
	err := query.Preload("Company").
		Order(sortCol + " " + sortOrder).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&internships).Error
	if err == nil && len(internships) > 0 {
		ptrs := make([]*models.Internship, len(internships))
		for i := range internships {
			ptrs[i] = &internships[i]
		}
		r.attachAssignedMentors(ptrs)
	}
	return internships, total, err
}

func (r *gormInternshipRepository) ListAllAdmin(filter InternshipFilter) ([]models.Internship, int64, error) {
	query := r.db.Model(&models.Internship{}).
		Joins("LEFT JOIN companies ON companies.id = internships.company_id").
		Joins("LEFT JOIN users ON users.id = internships.student_id").
		Where("internships.status = ?", models.RecordStatusActive)

	if filter.MentorID > 0 {
		query = query.Joins("INNER JOIN mentor_mappings ON mentor_mappings.student_id = internships.student_id AND mentor_mappings.status = ?", models.RecordStatusActive).
			Where("mentor_mappings.mentor_id = ?", filter.MentorID)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		query = query.Where("(internships.role LIKE ? OR companies.name LIKE ? OR users.name LIKE ? OR users.email LIKE ?)", like, like, like, like)
	}
	if status := strings.TrimSpace(filter.LifecycleStatus); status != "" {
		query = query.Where("internships.lifecycle_status = ?", status)
	}
	if filter.CompanyID > 0 {
		query = query.Where("internships.company_id = ?", filter.CompanyID)
	}
	if filter.StudentID > 0 {
		query = query.Where("internships.student_id = ?", filter.StudentID)
	}
	if filter.StartDateFrom != "" {
		query = query.Where("internships.start_date >= ?", filter.StartDateFrom)
	}
	if filter.EndDateTo != "" {
		query = query.Where("internships.end_date <= ?", filter.EndDateTo)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var items []models.Internship
	err := query.Preload("Company").Preload("Student").
		Order("internships.updated_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error
	if err == nil && len(items) > 0 {
		ptrs := make([]*models.Internship, len(items))
		for i := range items {
			ptrs[i] = &items[i]
		}
		r.attachAssignedMentors(ptrs)
	}
	return items, total, err
}

func (r *gormInternshipRepository) Update(internship *models.Internship) error {
	return r.db.Save(internship).Error
}

func (r *gormInternshipRepository) AssignMentor(internshipID, mentorID uint64) error {
	res := r.db.Model(&models.Internship{}).
		Where("id = ? AND status = ?", internshipID, models.RecordStatusActive).
		Update("mentor_user_id", mentorID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrInternshipNotFound
	}
	return nil
}

func (r *gormInternshipRepository) SoftDelete(id uint64) error {
	return r.db.Model(&models.Internship{}).
		Where("id = ? AND status = ?", id, models.RecordStatusActive).
		Update("status", models.RecordStatusDeleted).Error
}

// TransitionLifecycle atomically locks the internship row, verifies expectedStatus,
// and applies the transition updates within a database transaction.
func (r *gormInternshipRepository) TransitionLifecycle(id uint64, expectedStatus string, updates map[string]interface{}) (*models.Internship, error) {
	var updated models.Internship

	err := r.db.Transaction(func(tx *gorm.DB) error {
		var current models.Internship
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND status = ?", id, models.RecordStatusActive).
			First(&current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInternshipNotFound
			}
			return err
		}

		if current.LifecycleStatus != expectedStatus {
			return ErrTransitionConflict
		}

		res := tx.Model(&models.Internship{}).
			Where("id = ? AND lifecycle_status = ? AND status = ?", id, expectedStatus, models.RecordStatusActive).
			Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrTransitionConflict
		}

		return tx.Preload("Company").
			Where("id = ? AND status = ?", id, models.RecordStatusActive).
			First(&updated).Error
	})
	if err != nil {
		return nil, err
	}

	return &updated, nil
}

func (r *gormInternshipRepository) ReviewOffer(id uint64, updates map[string]interface{}) (*models.Internship, error) {
	res := r.db.Model(&models.Internship{}).
		Where("id = ? AND lifecycle_status = ? AND offer_approval_status = ? AND status = ?",
			id, models.LifecycleOffered, models.OfferApprovalPending, models.RecordStatusActive).
		Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		if _, err := r.FindByID(id); err != nil {
			return nil, err
		}
		return nil, ErrTransitionConflict
	}
	return r.FindByID(id)
}

func (r *gormInternshipRepository) HasReachedOfferedStatus(studentID uint64) (bool, error) {
	var count int64
	err := r.db.Model(&models.Internship{}).
		Where("student_id = ? AND status = ?", studentID, models.RecordStatusActive).
		Where("((lifecycle_status = ? AND offer_approval_status = ?) OR lifecycle_status IN ?)",
			models.LifecycleOffered, models.OfferApprovalApproved, []string{models.LifecycleJoined, models.LifecycleCompleted}).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *gormInternshipRepository) attachAssignedMentors(internships []*models.Internship) {
	if len(internships) == 0 {
		return
	}
	mentorIDSet := make(map[uint64]struct{}, len(internships))
	var mentorIDs []uint64
	for _, item := range internships {
		if item == nil || item.MentorUserID == nil || *item.MentorUserID == 0 {
			continue
		}
		if _, seen := mentorIDSet[*item.MentorUserID]; !seen {
			mentorIDSet[*item.MentorUserID] = struct{}{}
			mentorIDs = append(mentorIDs, *item.MentorUserID)
		}
	}
	if len(mentorIDs) == 0 {
		return
	}

	var mentors []models.User
	if err := r.db.Where("id IN ? AND status = ?", mentorIDs, models.RecordStatusActive).
		Find(&mentors).Error; err != nil {
		return
	}

	mentorByID := make(map[uint64]*models.User, len(mentors))
	for i := range mentors {
		mentorByID[mentors[i].ID] = &mentors[i]
	}

	for _, item := range internships {
		if item != nil && item.MentorUserID != nil {
			if m, ok := mentorByID[*item.MentorUserID]; ok {
				item.Mentor = m
			}
		}
	}
}
