package models

import "time"

// Internship lifecycle status constants (separate from soft-delete RecordStatus).
const (
	LifecycleDraft     = "draft"
	LifecycleApplied   = "applied"
	LifecycleOffered   = "offered"
	LifecycleJoined    = "joined"
	LifecycleCompleted = "completed"
	LifecycleCancelled = "cancelled"

	OfferApprovalNone     = "none"
	OfferApprovalPending  = "pending"
	OfferApprovalApproved = "approved"
	OfferApprovalRejected = "rejected"
)

// Internship represents a student's internship record in the internships table.
type Internship struct {
	ID                  uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	StudentID           uint64     `gorm:"not null" json:"student_id"`
	CompanyID           uint64     `gorm:"not null" json:"company_id"`
	RoleTitle           string     `gorm:"column:role;size:200;not null" json:"role_title"`
	Description         *string    `gorm:"type:text" json:"description,omitempty"`
	StartDate           *time.Time `gorm:"type:date" json:"start_date,omitempty"`
	EndDate             *time.Time `gorm:"type:date" json:"end_date,omitempty"`
	LifecycleStatus     string     `gorm:"type:enum('draft','applied','offered','joined','completed','cancelled');not null;default:'draft'" json:"lifecycle_status"`
	AppliedAt           *time.Time `json:"applied_at,omitempty"`
	OfferedAt           *time.Time `json:"offered_at,omitempty"`
	JoinedAt            *time.Time `json:"joined_at,omitempty"`
	CompletedAt         *time.Time `json:"completed_at,omitempty"`
	CancelledAt         *time.Time `json:"cancelled_at,omitempty"`
	CancellationReason  *string    `gorm:"type:text" json:"cancellation_reason,omitempty"`
	OfferLetterPath     *string    `gorm:"size:500" json:"-"`
	CompletionDocPath   *string    `gorm:"size:500" json:"-"`
	OfferApprovalStatus string     `gorm:"type:enum('none','pending','approved','rejected');not null;default:'none'" json:"offer_approval_status"`
	OfferReviewedBy     *uint64    `json:"offer_reviewed_by,omitempty"`
	OfferReviewRemark   *string    `gorm:"type:text" json:"offer_review_remark,omitempty"`
	OfferReviewedAt     *time.Time `json:"offer_reviewed_at,omitempty"`
	MentorUserID        *uint64    `json:"mentor_user_id,omitempty"`
	Status              string     `gorm:"type:char(1);not null;default:'1'" json:"status"`
	CreatedAt           time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	Company *Company `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
	Student *User    `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Mentor  *User    `gorm:"-" json:"mentor,omitempty"`
}

// TableName overrides the GORM table name.
func (Internship) TableName() string {
	return "internships"
}
