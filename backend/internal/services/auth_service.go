package services

import (
	"errors"
	"strings"
	"time"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/utils"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountInactive    = errors.New("account is inactive")
)

// LoginResult holds the JWT token and safe user summary returned upon login.
type LoginResult struct {
	Token string             `json:"token"`
	User  models.UserSummary `json:"user"`
}

// AuthService defines authentication business operations.
type AuthService interface {
	Login(email string, password string) (*LoginResult, error)
	GetCurrentUser(userID uint64) (*models.UserSummary, error)
}

type authService struct {
	userRepo  repositories.UserRepository
	jwtSecret string
	jwtExpiry time.Duration
}

// NewAuthService creates an AuthService with the given user repository and JWT settings.
func NewAuthService(userRepo repositories.UserRepository, jwtSecret string, jwtExpiry time.Duration) AuthService {
	return &authService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpiry: jwtExpiry,
	}
}

// Login authenticates a user by email and password, rejecting inactive or soft-deleted accounts.
func (s *authService) Login(email string, password string) (*LoginResult, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	if normalizedEmail == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.userRepo.FindByEmail(normalizedEmail)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Reject inactive or soft-deleted accounts with a generic error message.
	if !user.IsActive || user.Status != models.RecordStatusActive {
		return nil, ErrInvalidCredentials
	}

	if err := utils.VerifyPassword(user.PasswordHash, password); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := utils.GenerateToken(user.ID, user.Role, s.jwtSecret, s.jwtExpiry)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token: token,
		User:  user.ToSummary(),
	}, nil
}

// GetCurrentUser returns the authenticated user's safe profile if still active.
func (s *authService) GetCurrentUser(userID uint64) (*models.UserSummary, error) {
	if userID == 0 {
		return nil, repositories.ErrUserNotFound
	}

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	if !user.IsActive || user.Status != models.RecordStatusActive {
		return nil, ErrAccountInactive
	}

	summary := user.ToSummary()
	return &summary, nil
}
