package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/utils"
)

var (
	ErrInvalidCredentials      = errors.New("invalid email or password")
	ErrAccountInactive         = errors.New("account is inactive")
	ErrGoogleAuthNotConfigured = errors.New("google sign-in is not configured")
	ErrInvalidGoogleToken      = errors.New("invalid google credential")
	ErrGoogleUserNotFound      = errors.New("no active account matches this google email")
)

// LoginResult holds the JWT token and safe user summary returned upon login.
type LoginResult struct {
	Token string             `json:"token"`
	User  models.UserSummary `json:"user"`
}

// AuthService defines authentication business operations.
type AuthService interface {
	Login(email string, password string) (*LoginResult, error)
	GoogleLogin(idToken string) (*LoginResult, error)
	GoogleClientID() string
	GetCurrentUser(userID uint64) (*models.UserSummary, error)
}

type authService struct {
	userRepo       repositories.UserRepository
	jwtSecret      string
	jwtExpiry      time.Duration
	googleClientID string
	httpClient     *http.Client
}

// NewAuthService creates an AuthService with the given user repository, JWT settings, and optional Google Client ID.
func NewAuthService(userRepo repositories.UserRepository, jwtSecret string, jwtExpiry time.Duration, googleClientID string) AuthService {
	return &authService{
		userRepo:       userRepo,
		jwtSecret:      jwtSecret,
		jwtExpiry:      jwtExpiry,
		googleClientID: strings.TrimSpace(googleClientID),
		httpClient:     &http.Client{Timeout: 8 * time.Second},
	}
}

// GoogleClientID returns the configured Google OAuth Client ID, if any.
func (s *authService) GoogleClientID() string {
	return s.googleClientID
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

type googleTokenInfo struct {
	Aud           string `json:"aud"`
	Email         string `json:"email"`
	EmailVerified any    `json:"email_verified"`
}

// GoogleLogin verifies a Google ID token, matches an active InternTrack account by email, and issues a JWT.
func (s *authService) GoogleLogin(idToken string) (*LoginResult, error) {
	if s.googleClientID == "" {
		return nil, ErrGoogleAuthNotConfigured
	}
	trimmedToken := strings.TrimSpace(idToken)
	if trimmedToken == "" {
		return nil, ErrInvalidGoogleToken
	}

	endpoint := "https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(trimmedToken)
	resp, err := s.httpClient.Get(endpoint)
	if err != nil {
		return nil, ErrInvalidGoogleToken
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, ErrInvalidGoogleToken
	}

	var info googleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, ErrInvalidGoogleToken
	}

	verified := strings.EqualFold(fmt.Sprint(info.EmailVerified), "true")
	if info.Aud != s.googleClientID || !verified {
		return nil, ErrInvalidGoogleToken
	}

	normalizedEmail := strings.ToLower(strings.TrimSpace(info.Email))
	if normalizedEmail == "" {
		return nil, ErrInvalidGoogleToken
	}

	user, err := s.userRepo.FindByEmail(normalizedEmail)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			return nil, ErrGoogleUserNotFound
		}
		return nil, err
	}

	if !user.IsActive || user.Status != models.RecordStatusActive {
		return nil, ErrAccountInactive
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
