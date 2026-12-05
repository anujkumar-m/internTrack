package services

import (
	"errors"
	"strings"
	"time"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
)

var (
	ErrCompanyNotApproved     = errors.New("selected company is not active or approved")
	ErrForbiddenAccess        = errors.New("you are not authorized to access this internship")
	ErrInvalidDateRange       = errors.New("end_date must be on or after start_date")
	ErrInvalidDateFormat      = errors.New("invalid date format; expected YYYY-MM-DD")
	ErrInternshipNotEditable  = errors.New("internship can only be edited in draft or applied status")
	ErrInternshipNotDeletable = errors.New("students can only delete internships in draft status")
)

// InternshipCreateInput is an explicit DTO containing only permitted creation fields.
type InternshipCreateInput struct {
	CompanyID   uint64  `json:"company_id" binding:"required,gt=0"`
	RoleTitle   string  `json:"role_title" binding:"required,min=2,max=200"`
	Description *string `json:"description" binding:"omitempty,max=4000"`
	StartDate   *string `json:"start_date" binding:"omitempty"`
	EndDate     *string `json:"end_date" binding:"omitempty"`
}

// InternshipUpdateInput is an explicit DTO containing only permitted editable fields.
type InternshipUpdateInput struct {
	CompanyID   uint64  `json:"company_id" binding:"required,gt=0"`
	RoleTitle   string  `json:"role_title" binding:"required,min=2,max=200"`
	Description *string `json:"description" binding:"omitempty,max=4000"`
	StartDate   *string `json:"start_date" binding:"omitempty"`
	EndDate     *string `json:"end_date" binding:"omitempty"`
}

// InternshipService defines business logic for internship management.
type InternshipService interface {
	CreateInternship(studentID uint64, input InternshipCreateInput) (*models.Internship, error)
	ListStudentInternships(studentID uint64, filter repositories.InternshipFilter) ([]models.Internship, int64, error)
	ListAllInternships(callerRole string, filter repositories.InternshipFilter) ([]models.Internship, int64, error)
	GetInternshipDetails(id uint64, callerID uint64, callerRole string) (*models.Internship, error)
	UpdateInternship(id uint64, studentID uint64, input InternshipUpdateInput) (*models.Internship, error)
	DeleteInternship(id uint64, callerID uint64, callerRole string) error
}

type internshipService struct {
	internshipRepo repositories.InternshipRepository
	companyRepo    repositories.CompanyRepository
	mappingRepo    repositories.MentorMappingRepository
}

// NewInternshipService creates an InternshipService with its required repositories.
func NewInternshipService(
	internshipRepo repositories.InternshipRepository,
	companyRepo repositories.CompanyRepository,
	mappingRepo repositories.MentorMappingRepository,
) InternshipService {
	return &internshipService{
		internshipRepo: internshipRepo,
		companyRepo:    companyRepo,
		mappingRepo:    mappingRepo,
	}
}

func (s *internshipService) CreateInternship(studentID uint64, input InternshipCreateInput) (*models.Internship, error) {
	company, err := s.companyRepo.FindByID(input.CompanyID)
	if err != nil {
		if errors.Is(err, repositories.ErrCompanyNotFound) {
			return nil, ErrCompanyNotApproved
		}
		return nil, err
	}
	if !company.IsActive || company.Status != models.RecordStatusActive {
		return nil, ErrCompanyNotApproved
	}

	startDate, endDate, err := parseDateRange(input.StartDate, input.EndDate)
	if err != nil {
		return nil, err
	}
	if startDate == nil || endDate == nil {
		return nil, ErrMissingRequiredDate
	}

	internship := &models.Internship{
		StudentID:       studentID,
		CompanyID:       company.ID,
		RoleTitle:       strings.TrimSpace(input.RoleTitle),
		Description:     trimOptional(input.Description),
		StartDate:       startDate,
		EndDate:         endDate,
		LifecycleStatus: models.LifecycleDraft,
		Status:          models.RecordStatusActive,
	}

	if err := s.internshipRepo.Create(internship); err != nil {
		return nil, err
	}
	internship.Company = company
	return internship, nil
}

func (s *internshipService) ListStudentInternships(studentID uint64, filter repositories.InternshipFilter) ([]models.Internship, int64, error) {
	return s.internshipRepo.ListByStudent(studentID, filter)
}

func (s *internshipService) ListAllInternships(callerRole string, filter repositories.InternshipFilter) ([]models.Internship, int64, error) {
	if callerRole != models.RoleAdmin {
		return nil, 0, ErrForbiddenAccess
	}
	return s.internshipRepo.ListAllAdmin(filter)
}

func (s *internshipService) GetInternshipDetails(id uint64, callerID uint64, callerRole string) (*models.Internship, error) {
	internship, err := s.internshipRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	switch callerRole {
	case models.RoleAdmin:
		return internship, nil
	case models.RoleStudent:
		if internship.StudentID != callerID {
			return nil, ErrForbiddenAccess
		}
		return internship, nil
	case models.RoleMentor:
		assigned, err := s.mappingRepo.IsMentorAssignedToStudent(callerID, internship.StudentID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrForbiddenAccess
		}
		return internship, nil
	default:
		return nil, ErrForbiddenAccess
	}
}

func (s *internshipService) UpdateInternship(id uint64, studentID uint64, input InternshipUpdateInput) (*models.Internship, error) {
	internship, err := s.internshipRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if internship.StudentID != studentID {
		return nil, ErrForbiddenAccess
	}

	if internship.LifecycleStatus != models.LifecycleDraft && internship.LifecycleStatus != models.LifecycleApplied {
		return nil, ErrInternshipNotEditable
	}

	company, err := s.companyRepo.FindByID(input.CompanyID)
	if err != nil {
		if errors.Is(err, repositories.ErrCompanyNotFound) {
			return nil, ErrCompanyNotApproved
		}
		return nil, err
	}
	if !company.IsActive || company.Status != models.RecordStatusActive {
		return nil, ErrCompanyNotApproved
	}

	startDate, endDate, err := parseDateRange(input.StartDate, input.EndDate)
	if err != nil {
		return nil, err
	}
	if startDate == nil || endDate == nil {
		return nil, ErrMissingRequiredDate
	}

	internship.CompanyID = company.ID
	internship.Company = company
	internship.RoleTitle = strings.TrimSpace(input.RoleTitle)
	internship.Description = trimOptional(input.Description)
	internship.StartDate = startDate
	internship.EndDate = endDate

	if err := s.internshipRepo.Update(internship); err != nil {
		return nil, err
	}
	return internship, nil
}

func (s *internshipService) DeleteInternship(id uint64, callerID uint64, callerRole string) error {
	internship, err := s.internshipRepo.FindByID(id)
	if err != nil {
		return err
	}

	switch callerRole {
	case models.RoleAdmin:
		return s.internshipRepo.SoftDelete(internship.ID)
	case models.RoleStudent:
		if internship.StudentID != callerID {
			return ErrForbiddenAccess
		}
		if internship.LifecycleStatus != models.LifecycleDraft {
			return ErrInternshipNotDeletable
		}
		return s.internshipRepo.SoftDelete(internship.ID)
	default:
		return ErrForbiddenAccess
	}
}

func parseDateRange(startRaw, endRaw *string) (*time.Time, *time.Time, error) {
	startDate, err := parseOptionalDate(startRaw)
	if err != nil {
		return nil, nil, err
	}
	endDate, err := parseOptionalDate(endRaw)
	if err != nil {
		return nil, nil, err
	}
	if startDate != nil && endDate != nil && endDate.Before(*startDate) {
		return nil, nil, ErrInvalidDateRange
	}
	return startDate, endDate, nil
}

func parseOptionalDate(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return nil, ErrInvalidDateFormat
	}
	return &parsed, nil
}
