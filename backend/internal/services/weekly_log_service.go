package services

import (
	"errors"
	"strings"
	"time"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
)

var (
	ErrInternshipNotJoined = errors.New("weekly logs can only be submitted after the internship reaches joined status")
	ErrInvalidWeekNumber   = errors.New("week_no must be a positive integer greater than zero")
	ErrWorkSummaryRequired = errors.New("work_summary is required")
	ErrLogNotResubmittable = errors.New("only rejected weekly logs can be resubmitted")
)

// WeeklyLogInput is the explicit DTO for submitting a new weekly progress log.
type WeeklyLogInput struct {
	WeekNo         uint    `json:"week_no" binding:"required,gt=0"`
	WorkSummary    string  `json:"work_summary" binding:"required"`
	TasksCompleted *string `json:"tasks_completed"`
	SkillsLearned  *string `json:"skills_learned"`
	Challenges     *string `json:"challenges"`
	NextWeekPlan   *string `json:"next_week_plan"`
}

// WeeklyLogResubmitInput is the explicit DTO for resubmitting a rejected weekly log.
type WeeklyLogResubmitInput struct {
	WorkSummary    string  `json:"work_summary" binding:"required"`
	TasksCompleted *string `json:"tasks_completed"`
	SkillsLearned  *string `json:"skills_learned"`
	Challenges     *string `json:"challenges"`
	NextWeekPlan   *string `json:"next_week_plan"`
}

// WeeklyLogService defines business logic for weekly progress reporting.
type WeeklyLogService interface {
	SubmitLog(internshipID, studentID uint64, input WeeklyLogInput) (*models.WeeklyLog, error)
	ListInternshipLogs(internshipID, callerID uint64, callerRole string) ([]models.WeeklyLog, error)
	ResubmitLog(logID, studentID uint64, input WeeklyLogResubmitInput) (*models.WeeklyLog, error)
}

type weeklyLogService struct {
	logRepo        repositories.WeeklyLogRepository
	internshipRepo repositories.InternshipRepository
	mappingRepo    repositories.MentorMappingRepository
}

// NewWeeklyLogService creates a WeeklyLogService with its required repositories.
func NewWeeklyLogService(
	logRepo repositories.WeeklyLogRepository,
	internshipRepo repositories.InternshipRepository,
	mappingRepo repositories.MentorMappingRepository,
) WeeklyLogService {
	return &weeklyLogService{
		logRepo:        logRepo,
		internshipRepo: internshipRepo,
		mappingRepo:    mappingRepo,
	}
}

func (s *weeklyLogService) SubmitLog(internshipID, studentID uint64, input WeeklyLogInput) (*models.WeeklyLog, error) {
	if input.WeekNo == 0 {
		return nil, ErrInvalidWeekNumber
	}
	summary := strings.TrimSpace(input.WorkSummary)
	if summary == "" {
		return nil, ErrWorkSummaryRequired
	}

	internship, err := s.internshipRepo.FindByID(internshipID)
	if err != nil {
		return nil, err
	}
	if internship.StudentID != studentID {
		return nil, ErrForbiddenAccess
	}
	if internship.LifecycleStatus != models.LifecycleJoined {
		return nil, ErrInternshipNotJoined
	}

	existing, err := s.logRepo.FindActiveByInternshipAndWeek(internship.ID, input.WeekNo)
	if err == nil && existing != nil {
		return nil, repositories.ErrDuplicateWeeklyLog
	}
	if err != nil && !errors.Is(err, repositories.ErrWeeklyLogNotFound) {
		return nil, err
	}

	log := &models.WeeklyLog{
		InternshipID:   internship.ID,
		StudentID:      studentID,
		WeekNo:         input.WeekNo,
		WorkSummary:    summary,
		TasksCompleted: trimOptional(input.TasksCompleted),
		SkillsLearned:  trimOptional(input.SkillsLearned),
		Challenges:     trimOptional(input.Challenges),
		NextWeekPlan:   trimOptional(input.NextWeekPlan),
		ReviewStatus:   models.LogStatusSubmitted,
		SubmittedAt:    time.Now().UTC(),
		Status:         models.RecordStatusActive,
	}

	if err := s.logRepo.Create(log); err != nil {
		return nil, err
	}
	return log, nil
}

func (s *weeklyLogService) ListInternshipLogs(internshipID, callerID uint64, callerRole string) ([]models.WeeklyLog, error) {
	internship, err := s.internshipRepo.FindByID(internshipID)
	if err != nil {
		return nil, err
	}

	switch callerRole {
	case models.RoleAdmin:
		// Admin permitted
	case models.RoleStudent:
		if internship.StudentID != callerID {
			return nil, ErrForbiddenAccess
		}
	case models.RoleMentor:
		assigned, err := s.mappingRepo.IsMentorAssignedToStudent(callerID, internship.StudentID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrForbiddenAccess
		}
	default:
		return nil, ErrForbiddenAccess
	}

	return s.logRepo.ListByInternship(internship.ID)
}

func (s *weeklyLogService) ResubmitLog(logID, studentID uint64, input WeeklyLogResubmitInput) (*models.WeeklyLog, error) {
	summary := strings.TrimSpace(input.WorkSummary)
	if summary == "" {
		return nil, ErrWorkSummaryRequired
	}

	log, err := s.logRepo.FindByID(logID)
	if err != nil {
		return nil, err
	}
	if log.StudentID != studentID {
		return nil, ErrForbiddenAccess
	}
	if log.ReviewStatus != models.LogStatusRejected {
		return nil, ErrLogNotResubmittable
	}

	internship, err := s.internshipRepo.FindByID(log.InternshipID)
	if err != nil {
		return nil, err
	}
	if internship.LifecycleStatus != models.LifecycleJoined {
		return nil, ErrInternshipNotJoined
	}

	log.WorkSummary = summary
	log.TasksCompleted = trimOptional(input.TasksCompleted)
	log.SkillsLearned = trimOptional(input.SkillsLearned)
	log.Challenges = trimOptional(input.Challenges)
	log.NextWeekPlan = trimOptional(input.NextWeekPlan)
	log.ReviewStatus = models.LogStatusSubmitted
	log.SubmittedAt = time.Now().UTC()

	if err := s.logRepo.Update(log); err != nil {
		return nil, err
	}
	return log, nil
}
