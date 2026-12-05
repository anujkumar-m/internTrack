package services

import (
	"errors"
	"strings"
	"time"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
)

var (
	ErrTempRequestAlreadyReviewed = errors.New("only pending temporary mentor requests can be reviewed")
	ErrTempMentorRequired         = errors.New("temporary_mentor_id is required when approving a request")
	ErrSameMentorNotAllowed       = errors.New("temporary mentor must be different from the requesting mentor")
	ErrTempReasonRequired         = errors.New("reason is required")
)

// TempMentorRequestInput is the DTO for an assigned mentor requesting temporary coverage.
type TempMentorRequestInput struct {
	StudentID uint64 `json:"student_id" binding:"required,gt=0"`
	StartDate string `json:"start_date" binding:"required"`
	EndDate   string `json:"end_date" binding:"required"`
	Reason    string `json:"reason" binding:"required"`
}

// AdminDirectTempMentorInput is the DTO for an admin directly assigning a temporary mentor.
type AdminDirectTempMentorInput struct {
	StudentID         uint64 `json:"student_id" binding:"required,gt=0"`
	TemporaryMentorID uint64 `json:"temporary_mentor_id" binding:"required,gt=0"`
	StartDate         string `json:"start_date" binding:"required"`
	EndDate           string `json:"end_date" binding:"required"`
	Reason            string `json:"reason" binding:"required"`
}

// TempMentorReviewInput is the DTO for an admin approving or rejecting a mentor request.
type TempMentorReviewInput struct {
	Action            string  `json:"action" binding:"required"`
	TemporaryMentorID *uint64 `json:"temporary_mentor_id"`
	Remark            string  `json:"remark"`
}

// TemporaryMentorService defines business logic for temporary mentor requests and allocations.
type TemporaryMentorService interface {
	CreateMentorRequest(mentorID uint64, input TempMentorRequestInput) (*models.TemporaryMentorRequest, error)
	ListMentorRequests(mentorID uint64) ([]models.TemporaryMentorRequest, error)
	AdminDirectAssign(adminID uint64, input AdminDirectTempMentorInput) (*models.TemporaryMentorRequest, error)
	AdminListRequests(statusFilter string) ([]models.TemporaryMentorRequest, error)
	AdminReviewRequest(id, adminID uint64, input TempMentorReviewInput) (*models.TemporaryMentorRequest, error)
	AdminRevoke(id uint64) error
}

type temporaryMentorService struct {
	tempRepo    repositories.TemporaryMentorRepository
	mappingRepo repositories.MentorMappingRepository
	userRepo    repositories.UserRepository
}

// NewTemporaryMentorService creates a TemporaryMentorService.
func NewTemporaryMentorService(
	tempRepo repositories.TemporaryMentorRepository,
	mappingRepo repositories.MentorMappingRepository,
	userRepo repositories.UserRepository,
) TemporaryMentorService {
	return &temporaryMentorService{
		tempRepo:    tempRepo,
		mappingRepo: mappingRepo,
		userRepo:    userRepo,
	}
}

func (s *temporaryMentorService) CreateMentorRequest(mentorID uint64, input TempMentorRequestInput) (*models.TemporaryMentorRequest, error) {
	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return nil, ErrTempReasonRequired
	}

	assigned, err := s.mappingRepo.IsMentorAssignedToStudent(mentorID, input.StudentID)
	if err != nil {
		return nil, err
	}
	if !assigned {
		return nil, ErrForbiddenAccess
	}

	startDate, endDate, err := parseTempDateRange(input.StartDate, input.EndDate)
	if err != nil {
		return nil, err
	}

	req := &models.TemporaryMentorRequest{
		StudentID:          input.StudentID,
		RequestingMentorID: &mentorID,
		StartDate:          startDate,
		EndDate:            endDate,
		Reason:             reason,
		RequestStatus:      models.TempRequestPending,
		Status:             models.RecordStatusActive,
	}
	if err := s.tempRepo.Create(req); err != nil {
		return nil, err
	}
	return s.tempRepo.FindByID(req.ID)
}

func (s *temporaryMentorService) ListMentorRequests(mentorID uint64) ([]models.TemporaryMentorRequest, error) {
	return s.tempRepo.ListByRequestingMentor(mentorID)
}

func (s *temporaryMentorService) AdminDirectAssign(adminID uint64, input AdminDirectTempMentorInput) (*models.TemporaryMentorRequest, error) {
	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return nil, ErrTempReasonRequired
	}

	if err := s.validateActiveStudent(input.StudentID); err != nil {
		return nil, err
	}
	if err := s.validateActiveMentor(input.TemporaryMentorID); err != nil {
		return nil, err
	}

	startDate, endDate, err := parseTempDateRange(input.StartDate, input.EndDate)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	req := &models.TemporaryMentorRequest{
		StudentID:         input.StudentID,
		TemporaryMentorID: &input.TemporaryMentorID,
		StartDate:         startDate,
		EndDate:           endDate,
		Reason:            reason,
		RequestStatus:     models.TempRequestApproved,
		ReviewedBy:        &adminID,
		ReviewedAt:        &now,
		Status:            models.RecordStatusActive,
	}
	if err := s.tempRepo.Create(req); err != nil {
		return nil, err
	}
	return s.tempRepo.FindByID(req.ID)
}

func (s *temporaryMentorService) AdminListRequests(statusFilter string) ([]models.TemporaryMentorRequest, error) {
	return s.tempRepo.ListAllAdmin(statusFilter)
}

func (s *temporaryMentorService) AdminReviewRequest(id, adminID uint64, input TempMentorReviewInput) (*models.TemporaryMentorRequest, error) {
	action := strings.ToLower(strings.TrimSpace(input.Action))
	if action != ReviewActionApprove && action != ReviewActionReject {
		return nil, ErrInvalidReviewAction
	}

	req, err := s.tempRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.RequestStatus != models.TempRequestPending {
		return nil, ErrTempRequestAlreadyReviewed
	}

	now := time.Now().UTC()
	remark := strings.TrimSpace(input.Remark)

	if action == ReviewActionReject {
		if remark == "" {
			return nil, ErrRejectionRemarkRequired
		}
		req.RequestStatus = models.TempRequestRejected
		req.ReviewRemark = &remark
		req.ReviewedBy = &adminID
		req.ReviewedAt = &now
	} else {
		if input.TemporaryMentorID == nil || *input.TemporaryMentorID == 0 {
			return nil, ErrTempMentorRequired
		}
		if req.RequestingMentorID != nil && *input.TemporaryMentorID == *req.RequestingMentorID {
			return nil, ErrSameMentorNotAllowed
		}
		if err := s.validateActiveMentor(*input.TemporaryMentorID); err != nil {
			return nil, err
		}
		req.RequestStatus = models.TempRequestApproved
		req.TemporaryMentorID = input.TemporaryMentorID
		if remark != "" {
			req.ReviewRemark = &remark
		}
		req.ReviewedBy = &adminID
		req.ReviewedAt = &now
	}

	if err := s.tempRepo.Update(req); err != nil {
		return nil, err
	}
	return s.tempRepo.FindByID(req.ID)
}

func (s *temporaryMentorService) AdminRevoke(id uint64) error {
	if _, err := s.tempRepo.FindByID(id); err != nil {
		return err
	}
	return s.tempRepo.SoftDelete(id)
}

func (s *temporaryMentorService) validateActiveStudent(studentID uint64) error {
	u, err := s.userRepo.FindByID(studentID)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			return ErrInvalidStudentAccount
		}
		return err
	}
	if !u.IsActive || u.Status != models.RecordStatusActive || u.Role != models.RoleStudent {
		return ErrInvalidStudentAccount
	}
	return nil
}

func (s *temporaryMentorService) validateActiveMentor(mentorID uint64) error {
	u, err := s.userRepo.FindByID(mentorID)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			return ErrInvalidMentorAccount
		}
		return err
	}
	if !u.IsActive || u.Status != models.RecordStatusActive || u.Role != models.RoleMentor {
		return ErrInvalidMentorAccount
	}
	return nil
}

func parseTempDateRange(startRaw, endRaw string) (time.Time, time.Time, error) {
	start, err := time.Parse("2006-01-02", strings.TrimSpace(startRaw))
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidDateFormat
	}
	end, err := time.Parse("2006-01-02", strings.TrimSpace(endRaw))
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidDateFormat
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, ErrInvalidDateRange
	}
	return start, end, nil
}
