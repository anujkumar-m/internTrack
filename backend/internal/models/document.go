package models

import "time"

const (
	DocumentTypeOffer      = "offer"
	DocumentTypeCompletion = "completion"
)

// InternshipDocument stores metadata and private storage paths for uploaded internship documents.
// Filesystem paths and internal stored filenames are never serialized in JSON responses.
type InternshipDocument struct {
	ID               uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	InternshipID     uint64    `gorm:"not null" json:"internship_id"`
	StudentID        uint64    `gorm:"not null" json:"student_id"`
	DocumentType     string    `gorm:"type:enum('offer','completion');not null" json:"document_type"`
	OriginalFilename string    `gorm:"size:255;not null" json:"original_filename"`
	StoredFilename   string    `gorm:"size:255;not null" json:"-"`
	StoragePath      string    `gorm:"size:500;not null" json:"-"`
	MimeType         string    `gorm:"size:100;not null" json:"mime_type"`
	FileSize         int64     `gorm:"not null" json:"file_size"`
	UploadedBy       uint64    `gorm:"not null" json:"uploaded_by"`
	Status           string    `gorm:"type:char(1);not null;default:'1'" json:"-"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName overrides the GORM table name.
func (InternshipDocument) TableName() string {
	return "internship_documents"
}
