package services

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"strings"
	"time"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/utils"
)

const (
	ActionApply    = "apply"
	ActionOffer    = "offer"
	ActionJoin     = "join"
	ActionComplete = "complete"
	ActionCancel   = "cancel"
)

var (
	ErrInvalidAction              = errors.New("invalid transition action; supported actions are apply, offer, join, complete, cancel")
	ErrInvalidTransition          = errors.New("lifecycle transition is not permitted from the current status")
	ErrMissingRequiredDate        = errors.New("required transition date (YYYY-MM-DD) is missing")
	ErrMissingOfferDocument       = errors.New("offer document is required before joining")
	ErrMissingCompletionDocument  = errors.New("completion document is required before completing the internship")
	ErrCancellationReasonRequired = errors.New("cancellation reason is required")
	ErrIncompleteWeeklyLogs       = errors.New("all required weekly logs must be submitted before completing the internship")
)

// allowedTransitions maps (current lifecycle_status -> action -> next lifecycle_status).
var allowedTransitions = map[string]map[string]string{
	models.LifecycleDraft: {
		ActionApply:  models.LifecycleApplied,
		ActionCancel: models.LifecycleCancelled,
	},
	models.LifecycleApplied: {
		ActionOffer:  models.LifecycleOffered,
		ActionCancel: models.LifecycleCancelled,
	},
	models.LifecycleOffered: {
		ActionJoin:   models.LifecycleJoined,
		ActionCancel: models.LifecycleCancelled,
	},
	models.LifecycleJoined: {
		ActionComplete: models.LifecycleCompleted,
		ActionCancel:   models.LifecycleCancelled,
	},
	models.LifecycleCompleted: {},
	models.LifecycleCancelled: {},
}

// TransitionInput holds the explicit fields accepted by POST /api/v1/internships/:id/transition.
// Client-supplied destination statuses are never accepted.
type TransitionInput struct {
	Action   string
	Date     string
	Reason   string
	Document *multipart.FileHeader
}

// LifecycleService handles internship lifecycle validation and atomic transitions.
type LifecycleService interface {
	Transition(internshipID uint64, callerID uint64, callerRole string, input TransitionInput) (*models.Internship, error)
}

type lifecycleService struct {
	internshipRepo repositories.InternshipRepository
	logRepo        repositories.WeeklyLogRepository
	storage        utils.DocumentStorage
}

// NewLifecycleService creates a LifecycleService with storage and repository access.
func NewLifecycleService(internshipRepo repositories.InternshipRepository, logRepo repositories.WeeklyLogRepository, storage utils.DocumentStorage) LifecycleService {
	return &lifecycleService{
		internshipRepo: internshipRepo,
		logRepo:        logRepo,
		storage:        storage,
	}
}

func (s *lifecycleService) Transition(internshipID uint64, callerID uint64, callerRole string, input TransitionInput) (*models.Internship, error) {
	action := strings.ToLower(strings.TrimSpace(input.Action))
	if !isSupportedAction(action) {
		return nil, ErrInvalidAction
	}

	if callerRole != models.RoleStudent && callerRole != models.RoleAdmin {
		return nil, ErrForbiddenAccess
	}

	internship, err := s.internshipRepo.FindByID(internshipID)
	if err != nil {
		return nil, err
	}

	if callerRole == models.RoleStudent && internship.StudentID != callerID {
		return nil, ErrForbiddenAccess
	}

	nextStatus, ok := allowedTransitions[internship.LifecycleStatus][action]
	if !ok {
		return nil, fmt.Errorf("%w: cannot perform %q from %q", ErrInvalidTransition, action, internship.LifecycleStatus)
	}

	updates := map[string]interface{}{
		"lifecycle_status": nextStatus,
	}
	now := time.Now().UTC()

	switch action {
	case ActionApply:
		ts, err := parseOptionalTransitionDate(input.Date, now)
		if err != nil {
			return nil, err
		}
		updates["applied_at"] = ts

	case ActionOffer:
		offerDate, err := parseRequiredTransitionDate(input.Date)
		if err != nil {
			return nil, err
		}
		hasExistingOffer := internship.OfferLetterPath != nil && strings.TrimSpace(*internship.OfferLetterPath) != ""
		if !hasExistingOffer && input.Document == nil {
			return nil, ErrMissingOfferDocument
		}
		updates["offered_at"] = offerDate
		if input.Document != nil {
			saved, err := s.storage.Upload(context.Background(), input.Document, "offers")
			if err != nil {
				return nil, err
			}
			updates["offer_letter_path"] = saved.StoragePath
		}

	case ActionJoin:
		joinDate, err := parseRequiredTransitionDate(input.Date)
		if err != nil {
			return nil, err
		}
		hasExistingOffer := internship.OfferLetterPath != nil && strings.TrimSpace(*internship.OfferLetterPath) != ""
		if !hasExistingOffer && input.Document == nil {
			return nil, ErrMissingOfferDocument
		}
		if input.Document != nil {
			saved, err := s.storage.Upload(context.Background(), input.Document, "offers")
			if err != nil {
				return nil, err
			}
			updates["offer_letter_path"] = saved.StoragePath
		}
		updates["joined_at"] = joinDate

	case ActionComplete:
		completeDate, err := parseRequiredTransitionDate(input.Date)
		if err != nil {
			return nil, err
		}
		if err := s.verifyAllWeeklyLogsSubmitted(internship); err != nil {
			return nil, err
		}
		hasExistingCompletion := internship.CompletionDocPath != nil && strings.TrimSpace(*internship.CompletionDocPath) != ""
		if !hasExistingCompletion && input.Document == nil {
			return nil, ErrMissingCompletionDocument
		}
		if input.Document != nil {
			saved, err := s.storage.Upload(context.Background(), input.Document, "completion")
			if err != nil {
				return nil, err
			}
			updates["completion_doc_path"] = saved.StoragePath
		}
		updates["completed_at"] = completeDate

	case ActionCancel:
		reason := strings.TrimSpace(input.Reason)
		if reason == "" {
			return nil, ErrCancellationReasonRequired
		}
		updates["cancelled_at"] = now
		updates["cancellation_reason"] = reason
	}

	return s.internshipRepo.TransitionLifecycle(internship.ID, internship.LifecycleStatus, updates)
}

func isSupportedAction(action string) bool {
	switch action {
	case ActionApply, ActionOffer, ActionJoin, ActionComplete, ActionCancel:
		return true
	default:
		return false
	}
}

func parseRequiredTransitionDate(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, ErrMissingRequiredDate
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, ErrInvalidDateFormat
	}
	return parsed, nil
}

func parseOptionalTransitionDate(raw string, fallback time.Time) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback, nil
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, ErrInvalidDateFormat
	}
	return parsed, nil
}

// RequiredWeeklyLogCount calculates the number of weeks between start_date and end_date (inclusive, minimum 1).
func RequiredWeeklyLogCount(startDate, endDate *time.Time) int {
	if startDate == nil || endDate == nil || endDate.Before(*startDate) {
		return 1
	}
	days := int(endDate.Sub(*startDate).Hours()/24) + 1
	if days < 1 {
		return 1
	}
	return (days + 6) / 7
}

func (s *lifecycleService) verifyAllWeeklyLogsSubmitted(internship *models.Internship) error {
	if s.logRepo == nil {
		return nil
	}
	required := RequiredWeeklyLogCount(internship.StartDate, internship.EndDate)
	logs, err := s.logRepo.ListByInternship(internship.ID)
	if err != nil {
		return err
	}

	submittedWeeks := make(map[uint]bool, len(logs))
	for _, l := range logs {
		if l.ReviewStatus != models.LogStatusRejected {
			submittedWeeks[l.WeekNo] = true
		}
	}

	completedCount := 0
	for w := uint(1); w <= uint(required); w++ {
		if submittedWeeks[w] {
			completedCount++
		}
	}
	if completedCount < required {
		return fmt.Errorf("%w: %d of %d week(s) submitted", ErrIncompleteWeeklyLogs, completedCount, required)
	}
	return nil
}
