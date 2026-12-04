package repositories

import (
	"errors"

	"interntrack-backend/internal/models"

	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("user not found")

// UserRepository defines persistence operations for users.
type UserRepository interface {
	FindByEmail(email string) (*models.User, error)
	FindByID(id uint64) (*models.User, error)
}

type gormUserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a GORM-backed UserRepository.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &gormUserRepository{db: db}
}

// FindByEmail returns an active (non-soft-deleted) user by email.
func (r *gormUserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ? AND status = ?", email, models.RecordStatusActive).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

// FindByID returns an active (non-soft-deleted) user by ID.
func (r *gormUserRepository) FindByID(id uint64) (*models.User, error) {
	var user models.User
	err := r.db.Where("id = ? AND status = ?", id, models.RecordStatusActive).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}
