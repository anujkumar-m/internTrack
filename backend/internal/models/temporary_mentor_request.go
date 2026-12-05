package models

import "time"

const (
	TempRequestPending  = "pending"
	TempRequestApproved = "approved"
	TempRequestRejected = "rejected"
)

// TemporaryMentorRequest represents a mentor-requested or admin-allocated temporary mentor assignment.
type TemporaryMentorRequest struct {
	ID                 uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	StudentID          uint64     `gorm:"not null" json:"student_id"`
	RequestingMentorID *uint64    `json:"requesting_mentor_id,omitempty"`
	TemporaryMentorID  *uint64    `json:"temporary_mentor_id,omitempty"`
	StartDate          time.Time  `gorm:"type:date;not null" json:"start_date"`
	EndDate            time.Time  `gorm:"type:date;not null" json:"end_date"`
	Reason             string     `gorm:"type:text;not null" json:"reason"`
	RequestStatus      string     `gorm:"type:enum('pending','approved','rejected');not null;default:'pending'" json:"request_status"`
	ReviewedBy         *uint64    `json:"reviewed_by,omitempty"`
	ReviewRemark       *string    `gorm:"type:text" json:"review_remark,omitempty"`
	ReviewedAt         *time.Time `json:"reviewed_at,omitempty"`
	Status             string     `gorm:"type:char(1);not null;default:'1'" json:"-"`
	CreatedAt          time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	Student          *User `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	RequestingMentor *User `gorm:"foreignKey:RequestingMentorID" json:"requesting_mentor,omitempty"`
	TemporaryMentor  *User `gorm:"foreignKey:TemporaryMentorID" json:"temporary_mentor,omitempty"`
}

// TableName overrides the GORM table name.
func (TemporaryMentorRequest) TableName() string {
	return "temporary_mentor_requests"
}
