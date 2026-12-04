package models

import "time"

const (
	LogStatusSubmitted = "submitted"
	LogStatusApproved  = "approved"
	LogStatusRejected  = "rejected"
)

// WeeklyLog represents a student's weekly internship progress report.
type WeeklyLog struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	InternshipID   uint64     `gorm:"not null" json:"internship_id"`
	StudentID      uint64     `gorm:"not null" json:"student_id"`
	WeekNo         uint       `gorm:"column:week_number;not null" json:"week_no"`
	WorkSummary    string     `gorm:"column:summary;type:text;not null" json:"work_summary"`
	TasksCompleted *string    `gorm:"type:text" json:"tasks_completed,omitempty"`
	SkillsLearned  *string    `gorm:"type:text" json:"skills_learned,omitempty"`
	Challenges     *string    `gorm:"type:text" json:"challenges,omitempty"`
	NextWeekPlan   *string    `gorm:"type:text" json:"next_week_plan,omitempty"`
	ReviewStatus   string     `gorm:"column:review_status;type:enum('submitted','approved','rejected');not null;default:'submitted'" json:"review_status"`
	ReviewedBy     *uint64    `json:"reviewed_by,omitempty"`
	ReviewRemark   *string    `gorm:"type:text" json:"review_remark,omitempty"`
	SubmittedAt    time.Time  `gorm:"not null" json:"submitted_at"`
	ReviewedAt     *time.Time `json:"reviewed_at,omitempty"`
	Status         string     `gorm:"type:char(1);not null;default:'1'" json:"-"`
	CreatedAt      time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	Student    *User       `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Internship *Internship `gorm:"foreignKey:InternshipID" json:"internship,omitempty"`
}

// TableName overrides the GORM table name.
func (WeeklyLog) TableName() string {
	return "weekly_logs"
}
