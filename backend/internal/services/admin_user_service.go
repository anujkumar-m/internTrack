package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/utils"
)

var ErrInvalidUserRole = errors.New("role must be student, mentor, or admin")

// AdminCreateUserInput is the explicit DTO for creating a user.
type AdminCreateUserInput struct {
	Name       string  `json:"name" binding:"required,min=2,max=150"`
	Email      string  `json:"email" binding:"required,email,max=255"`
	Password   string  `json:"password" binding:"omitempty,min=8,max=128"`
	Role       string  `json:"role" binding:"required"`
	RollNumber *string `json:"roll_number" binding:"omitempty,max=64"`
	Department *string `json:"department" binding:"omitempty,max=120"`
}

// AdminUpdateUserInput is the explicit DTO for permitted profile updates (never modifies role or status).
type AdminUpdateUserInput struct {
	Name       string  `json:"name" binding:"required,min=2,max=150"`
	RollNumber *string `json:"roll_number" binding:"omitempty,max=64"`
	Department *string `json:"department" binding:"omitempty,max=120"`
}

// AdminUserStatusInput holds the payload for activating or deactivating a user account.
type AdminUserStatusInput struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

// AdminUserService defines admin operations for user management.
type AdminUserService interface {
	ListUsers(filter repositories.UserFilter) ([]models.User, int64, error)
	GetUserByID(id uint64) (*models.User, error)
	CreateUser(input AdminCreateUserInput) (*models.User, error)
	UpdateUser(id uint64, input AdminUpdateUserInput) (*models.User, error)
	SetUserActiveStatus(id uint64, isActive bool) (*models.User, error)
}

type adminUserService struct {
	userRepo repositories.UserRepository
}

// NewAdminUserService creates an AdminUserService backed by UserRepository.
func NewAdminUserService(userRepo repositories.UserRepository) AdminUserService {
	return &adminUserService{userRepo: userRepo}
}

func (s *adminUserService) ListUsers(filter repositories.UserFilter) ([]models.User, int64, error) {
	return s.userRepo.ListAll(filter)
}

func (s *adminUserService) GetUserByID(id uint64) (*models.User, error) {
	return s.userRepo.FindByID(id)
}

func (s *adminUserService) CreateUser(input AdminCreateUserInput) (*models.User, error) {
	role := strings.ToLower(strings.TrimSpace(input.Role))
	if role != models.RoleStudent && role != models.RoleMentor && role != models.RoleAdmin {
		return nil, ErrInvalidUserRole
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	if existing, err := s.userRepo.FindByEmail(email); err == nil && existing != nil {
		return nil, repositories.ErrDuplicateEmail
	} else if err != nil && !errors.Is(err, repositories.ErrUserNotFound) {
		return nil, err
	}

	rawPassword := strings.TrimSpace(input.Password)
	if rawPassword == "" {
		buf := make([]byte, 24)
		if _, err := rand.Read(buf); err != nil {
			return nil, err
		}
		rawPassword = hex.EncodeToString(buf)
	}

	hash, err := utils.HashPassword(rawPassword)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:         strings.TrimSpace(input.Name),
		Email:        email,
		PasswordHash: hash,
		Role:         role,
		RollNumber:   trimOptional(input.RollNumber),
		Department:   trimOptional(input.Department),
		IsActive:     true,
		Status:       models.RecordStatusActive,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *adminUserService) UpdateUser(id uint64, input AdminUpdateUserInput) (*models.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	user.Name = strings.TrimSpace(input.Name)
	user.RollNumber = trimOptional(input.RollNumber)
	user.Department = trimOptional(input.Department)

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *adminUserService) SetUserActiveStatus(id uint64, isActive bool) (*models.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	user.IsActive = isActive
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}
