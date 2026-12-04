package models

import "time"

// Company represents an approved organization in the companies table.
type Company struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name           string    `gorm:"size:200;not null;uniqueIndex" json:"name"`
	Website        *string   `gorm:"size:255" json:"website,omitempty"`
	Location       *string   `gorm:"size:200" json:"location,omitempty"`
	Description    *string   `gorm:"type:text" json:"description,omitempty"`
	ContactDetails *string   `gorm:"size:255" json:"contact_details,omitempty"`
	IsActive       bool      `gorm:"not null;default:true" json:"is_active"`
	Status         string    `gorm:"type:char(1);not null;default:'1'" json:"status"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName overrides the GORM table name.
func (Company) TableName() string {
	return "companies"
}
