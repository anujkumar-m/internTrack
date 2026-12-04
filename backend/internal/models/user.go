package models

import "time"

// Role constants supported by InternTrack.
const (
	RoleStudent = "student"
	RoleMentor  = "mentor"
	RoleAdmin   = "admin"
)

// Record status constants for soft deletion.
const (
	RecordStatusActive  = "1"
	RecordStatusDeleted = "0"
)

// User represents a record in the users table.
type User struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name         string    `gorm:"size:150;not null" json:"name"`
	Email        string    `gorm:"size:255;not null;uniqueIndex" json:"email"`
	PasswordHash string    `gorm:"column:password_hash;size:255;not null" json:"-"`
	Role         string    `gorm:"type:enum('student','mentor','admin');not null" json:"role"`
	RollNumber   *string   `gorm:"size:64" json:"roll_number,omitempty"`
	Department   *string   `gorm:"size:120" json:"department,omitempty"`
	IsActive     bool      `gorm:"not null;default:true" json:"is_active"`
	Status       string    `gorm:"type:char(1);not null;default:'1'" json:"status"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName overrides the GORM table name.
func (User) TableName() string {
	return "users"
}

// UserSummary is the safe public representation of an authenticated user.
type UserSummary struct {
	ID    uint64 `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// ToSummary converts a User entity to a safe UserSummary without sensitive fields.
func (u *User) ToSummary() UserSummary {
	return UserSummary{
		ID:    u.ID,
		Name:  u.Name,
		Email: u.Email,
		Role:  u.Role,
	}
}
