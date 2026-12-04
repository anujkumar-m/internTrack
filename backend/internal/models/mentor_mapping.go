package models

import "time"

// MentorMapping represents an active or historical mentor-to-student assignment.
type MentorMapping struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	MentorID   uint64    `gorm:"not null" json:"mentor_id"`
	StudentID  uint64    `gorm:"not null" json:"student_id"`
	AssignedBy uint64    `gorm:"not null" json:"assigned_by"`
	Status     string    `gorm:"type:char(1);not null;default:'1'" json:"status"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Mentor  *User `gorm:"foreignKey:MentorID" json:"mentor,omitempty"`
	Student *User `gorm:"foreignKey:StudentID" json:"student,omitempty"`
}

// TableName overrides the GORM table name.
func (MentorMapping) TableName() string {
	return "mentor_mappings"
}
