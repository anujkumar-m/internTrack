package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
)

var (
	ErrInternshipNotJoined  = errors.New("weekly logs can only be submitted after the internship reaches joined status")
	ErrInvalidWeekNumber    = errors.New("week_no must be a positive integer greater than zero")
	ErrWorkSummaryRequired  = errors.New("work_summary is required")
	ErrLogNotResubmittable  = errors.New("only rejected weekly logs can be resubmitted")
	ErrWeekOutOfRange       = errors.New("week_no exceeds the total weeks of this internship")
	ErrWeekNotStarted       = errors.New("this week has not started yet")
	ErrWeekDeadlinePassed   = errors.New("submission deadline for this week has passed; request a date extension from an admin")
	ErrWeekdayNotAllowed    = errors.New("weekly logs cannot be submitted Monday to Thursday; please submit between Friday and Sunday")
	ErrInvalidExtensionDate = errors.New("extended_until must be today or a future date (YYYY-MM-DD)")
)

// WeeklyLogExtensionInput is the explicit DTO for an admin granting a missed-week extension.
type WeeklyLogExtensionInput struct {
	InternshipID  uint64  `json:"internship_id" binding:"required,gt=0"`
	WeekNo        uint    `json:"week_no" binding:"required,gt=0"`
	ExtendedUntil string  `json:"extended_until" binding:"required"`
	Reason        *string `json:"reason" binding:"omitempty,max=1000"`
}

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
	GrantExtension(adminID uint64, input WeeklyLogExtensionInput) (*models.WeeklyLogExtension, error)
	ListExtensions() ([]models.WeeklyLogExtension, error)
}

type weeklyLogService struct {
	logRepo        repositories.WeeklyLogRepository
	internshipRepo repositories.InternshipRepository
	mappingRepo    repositories.MentorMappingRepository
	extRepo        repositories.WeeklyLogExtensionRepository
}

// NewWeeklyLogService creates a WeeklyLogService with its required repositories.
func NewWeeklyLogService(
	logRepo repositories.WeeklyLogRepository,
	internshipRepo repositories.InternshipRepository,
	mappingRepo repositories.MentorMappingRepository,
	extRepo repositories.WeeklyLogExtensionRepository,
) WeeklyLogService {
	return &weeklyLogService{
		logRepo:        logRepo,
		internshipRepo: internshipRepo,
		mappingRepo:    mappingRepo,
		extRepo:        extRepo,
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

	if err := s.validateWeekWindowOrExtension(internship, input.WeekNo); err != nil {
		return nil, err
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

func (s *weeklyLogService) GrantExtension(adminID uint64, input WeeklyLogExtensionInput) (*models.WeeklyLogExtension, error) {
	internship, err := s.internshipRepo.FindByID(input.InternshipID)
	if err != nil {
		return nil, err
	}

	totalWeeks := RequiredWeeklyLogCount(internship.StartDate, internship.EndDate)
	if int(input.WeekNo) > totalWeeks {
		return nil, fmt.Errorf("%w: internship spans %d week(s)", ErrWeekOutOfRange, totalWeeks)
	}

	extDate, err := time.Parse("2006-01-02", strings.TrimSpace(input.ExtendedUntil))
	if err != nil {
		return nil, ErrInvalidDateFormat
	}
	today := currentLocalDate()
	if extDate.Before(today) {
		return nil, ErrInvalidExtensionDate
	}

	ext := &models.WeeklyLogExtension{
		InternshipID:  internship.ID,
		StudentID:     internship.StudentID,
		WeekNo:        input.WeekNo,
		ExtendedUntil: extDate,
		Reason:        trimOptional(input.Reason),
		GrantedBy:     adminID,
		Status:        models.RecordStatusActive,
	}
	if err := s.extRepo.Create(ext); err != nil {
		return nil, err
	}
	return ext, nil
}

func (s *weeklyLogService) ListExtensions() ([]models.WeeklyLogExtension, error) {
	return s.extRepo.ListActive()
}

func (s *weeklyLogService) validateWeekWindowOrExtension(internship *models.Internship, weekNo uint) error {
	if internship.StartDate == nil || internship.EndDate == nil {
		return nil
	}

	totalWeeks := RequiredWeeklyLogCount(internship.StartDate, internship.EndDate)
	if int(weekNo) > totalWeeks {
		return fmt.Errorf("%w: internship spans %d week(s)", ErrWeekOutOfRange, totalWeeks)
	}

	start := normalizeDate(*internship.StartDate)
	end := normalizeDate(*internship.EndDate)
	weekStart := start.AddDate(0, 0, int(weekNo-1)*7)
	weekEnd := weekStart.AddDate(0, 0, 6)
	if weekEnd.After(end) {
		weekEnd = end
	}

	today := currentLocalDate()
	if today.Before(weekStart) {
		return fmt.Errorf("%w: week %d opens on %s", ErrWeekNotStarted, weekNo, weekStart.Format("2006-01-02"))
	}
	if today.After(weekEnd) {
		if s.extRepo != nil {
			ext, err := s.extRepo.FindLatestActive(internship.ID, weekNo)
			if err == nil && ext != nil && !today.After(normalizeDate(ext.ExtendedUntil)) {
				return nil
			}
			if err != nil && !errors.Is(err, repositories.ErrExtensionNotFound) {
				return err
			}
		}
		return fmt.Errorf("%w: week %d ended on %s", ErrWeekDeadlinePassed, weekNo, weekEnd.Format("2006-01-02"))
	}

	// Block Monday through Thursday during normal submission windows (Friday–Sunday only).
	switch time.Now().Weekday() {
	case time.Monday, time.Tuesday, time.Wednesday, time.Thursday:
		return ErrWeekdayNotAllowed
	}
	return nil
}

func normalizeDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func currentLocalDate() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}
