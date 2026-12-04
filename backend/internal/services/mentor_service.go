package services

import (
	"errors"
	"strings"
	"time"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
)

const (
	ReviewActionApprove = "approve"
	ReviewActionReject  = "reject"
)

var (
	ErrInvalidReviewAction     = errors.New("invalid review action; must be approve or reject")
	ErrRejectionRemarkRequired = errors.New("a non-empty remark is required when rejecting a weekly log")
)

// ReviewLogInput is the explicit DTO for approving or rejecting a weekly log.
// Reviewer identity is always derived from the authenticated JWT context.
type ReviewLogInput struct {
	Action string `json:"action" binding:"required"`
	Remark string `json:"remark"`
}

// MentorService handles mentor student monitoring and weekly log reviews.
type MentorService interface {
	ListAssignedStudents(mentorID uint64, search string, page, pageSize int) ([]models.User, int64, error)
	GetAssignedStudentInternships(mentorID, studentID uint64, filter repositories.InternshipFilter) ([]models.Internship, int64, error)
	ListPendingLogs(mentorID uint64) ([]models.WeeklyLog, error)
	ReviewWeeklyLog(logID, callerID uint64, callerRole string, input ReviewLogInput) (*models.WeeklyLog, error)
}

type mentorService struct {
	mappingRepo    repositories.MentorMappingRepository
	internshipRepo repositories.InternshipRepository
	logRepo        repositories.WeeklyLogRepository
}

// NewMentorService creates a MentorService with its required repositories.
func NewMentorService(
	mappingRepo repositories.MentorMappingRepository,
	internshipRepo repositories.InternshipRepository,
	logRepo repositories.WeeklyLogRepository,
) MentorService {
	return &mentorService{
		mappingRepo:    mappingRepo,
		internshipRepo: internshipRepo,
		logRepo:        logRepo,
	}
}

func (s *mentorService) ListAssignedStudents(mentorID uint64, search string, page, pageSize int) ([]models.User, int64, error) {
	return s.mappingRepo.ListAssignedStudents(mentorID, search, page, pageSize)
}

func (s *mentorService) GetAssignedStudentInternships(mentorID, studentID uint64, filter repositories.InternshipFilter) ([]models.Internship, int64, error) {
	assigned, err := s.mappingRepo.IsMentorAssignedToStudent(mentorID, studentID)
	if err != nil {
		return nil, 0, err
	}
	if !assigned {
		return nil, 0, ErrForbiddenAccess
	}

	return s.internshipRepo.ListByStudent(studentID, filter)
}

func (s *mentorService) ListPendingLogs(mentorID uint64) ([]models.WeeklyLog, error) {
	return s.logRepo.ListPendingByMentor(mentorID)
}

func (s *mentorService) ReviewWeeklyLog(logID, callerID uint64, callerRole string, input ReviewLogInput) (*models.WeeklyLog, error) {
	action := strings.ToLower(strings.TrimSpace(input.Action))
	if action != ReviewActionApprove && action != ReviewActionReject {
		return nil, ErrInvalidReviewAction
	}

	remark := strings.TrimSpace(input.Remark)
	if action == ReviewActionReject && remark == "" {
		return nil, ErrRejectionRemarkRequired
	}

	if callerRole != models.RoleMentor && callerRole != models.RoleAdmin {
		return nil, ErrForbiddenAccess
	}

	log, err := s.logRepo.FindByID(logID)
	if err != nil {
		return nil, err
	}

	if callerRole == models.RoleMentor {
		assigned, err := s.mappingRepo.IsMentorAssignedToStudent(callerID, log.StudentID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrForbiddenAccess
		}
	}

	if log.ReviewStatus != models.LogStatusSubmitted {
		return nil, repositories.ErrLogAlreadyReviewed
	}

	nextStatus := models.LogStatusApproved
	if action == ReviewActionReject {
		nextStatus = models.LogStatusRejected
	}

	now := time.Now().UTC()
	updates := map[string]interface{}{
		"review_status": nextStatus,
		"reviewed_by":   callerID,
		"reviewed_at":   now,
	}
	if remark != "" {
		updates["review_remark"] = remark
	} else {
		updates["review_remark"] = nil
	}

	return s.logRepo.ReviewLog(log.ID, updates)
}
