package models

import "time"

// WeeklyLogExtension represents an admin-granted deadline extension for a missed weekly log.
type WeeklyLogExtension struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	InternshipID  uint64    `gorm:"not null" json:"internship_id"`
	StudentID     uint64    `gorm:"not null" json:"student_id"`
	WeekNo        uint      `gorm:"column:week_number;not null" json:"week_no"`
	ExtendedUntil time.Time `gorm:"type:date;not null" json:"extended_until"`
	Reason        *string   `gorm:"type:text" json:"reason,omitempty"`
	GrantedBy     uint64    `gorm:"not null" json:"granted_by"`
	Status        string    `gorm:"type:char(1);not null;default:'1'" json:"-"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Student    *User       `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Internship *Internship `gorm:"foreignKey:InternshipID" json:"internship,omitempty"`
}

// TableName overrides the GORM table name.
func (WeeklyLogExtension) TableName() string {
	return "weekly_log_extensions"
}
