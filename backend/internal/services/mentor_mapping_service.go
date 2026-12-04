package services

import (
	"errors"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
)

var (
	ErrInvalidMentorAccount  = errors.New("selected mentor must be an active mentor account")
	ErrInvalidStudentAccount = errors.New("selected student must be an active student account")
)

// MentorMappingInput holds the fields for creating or updating a mentor-student assignment.
type MentorMappingInput struct {
	MentorID  uint64 `json:"mentor_id" binding:"required,gt=0"`
	StudentID uint64 `json:"student_id" binding:"required,gt=0"`
}

// MentorMappingService defines admin operations for managing mentor-student assignments.
type MentorMappingService interface {
	ListMappings(page, pageSize int) ([]models.MentorMapping, int64, error)
	CreateMapping(adminID uint64, input MentorMappingInput) (*models.MentorMapping, error)
	UpdateMapping(id, adminID uint64, input MentorMappingInput) (*models.MentorMapping, error)
	DeleteMapping(id uint64) error
}

type mentorMappingService struct {
	mappingRepo repositories.MentorMappingRepository
	userRepo    repositories.UserRepository
}

// NewMentorMappingService creates a MentorMappingService with mapping and user repositories.
func NewMentorMappingService(mappingRepo repositories.MentorMappingRepository, userRepo repositories.UserRepository) MentorMappingService {
	return &mentorMappingService{
		mappingRepo: mappingRepo,
		userRepo:    userRepo,
	}
}

func (s *mentorMappingService) ListMappings(page, pageSize int) ([]models.MentorMapping, int64, error) {
	return s.mappingRepo.ListActive(page, pageSize)
}

func (s *mentorMappingService) CreateMapping(adminID uint64, input MentorMappingInput) (*models.MentorMapping, error) {
	if err := s.validateMentorAndStudent(input.MentorID, input.StudentID); err != nil {
		return nil, err
	}

	existing, err := s.mappingRepo.FindActiveByStudent(input.StudentID)
	if err == nil && existing != nil {
		return nil, repositories.ErrDuplicateActiveMapping
	}
	if err != nil && !errors.Is(err, repositories.ErrMappingNotFound) {
		return nil, err
	}

	mapping := &models.MentorMapping{
		MentorID:   input.MentorID,
		StudentID:  input.StudentID,
		AssignedBy: adminID,
		Status:     models.RecordStatusActive,
	}
	if err := s.mappingRepo.Create(mapping); err != nil {
		return nil, err
	}
	return s.mappingRepo.FindByID(mapping.ID)
}

func (s *mentorMappingService) UpdateMapping(id, adminID uint64, input MentorMappingInput) (*models.MentorMapping, error) {
	mapping, err := s.mappingRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if err := s.validateMentorAndStudent(input.MentorID, input.StudentID); err != nil {
		return nil, err
	}

	if mapping.StudentID != input.StudentID {
		existing, err := s.mappingRepo.FindActiveByStudent(input.StudentID)
		if err == nil && existing != nil && existing.ID != mapping.ID {
			return nil, repositories.ErrDuplicateActiveMapping
		}
		if err != nil && !errors.Is(err, repositories.ErrMappingNotFound) {
			return nil, err
		}
	}

	mapping.MentorID = input.MentorID
	mapping.StudentID = input.StudentID
	mapping.AssignedBy = adminID

	if err := s.mappingRepo.Update(mapping); err != nil {
		return nil, err
	}
	return s.mappingRepo.FindByID(mapping.ID)
}

func (s *mentorMappingService) DeleteMapping(id uint64) error {
	if _, err := s.mappingRepo.FindByID(id); err != nil {
		return err
	}
	return s.mappingRepo.SoftDelete(id)
}

func (s *mentorMappingService) validateMentorAndStudent(mentorID, studentID uint64) error {
	mentor, err := s.userRepo.FindByID(mentorID)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			return ErrInvalidMentorAccount
		}
		return err
	}
	if !mentor.IsActive || mentor.Status != models.RecordStatusActive || mentor.Role != models.RoleMentor {
		return ErrInvalidMentorAccount
	}

	student, err := s.userRepo.FindByID(studentID)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			return ErrInvalidStudentAccount
		}
		return err
	}
	if !student.IsActive || student.Status != models.RecordStatusActive || student.Role != models.RoleStudent {
		return ErrInvalidStudentAccount
	}

	return nil
}
