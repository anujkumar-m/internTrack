package repositories

import (
	"errors"

	"interntrack-backend/internal/models"

	"gorm.io/gorm"
)

var ErrDocumentNotFound = errors.New("document not found")

// DocumentRepository defines persistence operations for internship documents.
type DocumentRepository interface {
	Create(doc *models.InternshipDocument) error
	FindByIDAndInternship(docID, internshipID uint64) (*models.InternshipDocument, error)
	ListByInternship(internshipID uint64) ([]models.InternshipDocument, error)
}

type gormDocumentRepository struct {
	db *gorm.DB
}

// NewDocumentRepository creates a GORM-backed DocumentRepository.
func NewDocumentRepository(db *gorm.DB) DocumentRepository {
	return &gormDocumentRepository{db: db}
}

func (r *gormDocumentRepository) Create(doc *models.InternshipDocument) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(doc).Error; err != nil {
			return err
		}

		// Sync path onto internship record so lifecycle transition checks see it.
		updates := map[string]interface{}{}
		switch doc.DocumentType {
		case models.DocumentTypeOffer:
			updates["offer_letter_path"] = doc.StoragePath
			if doc.FileSize > 0 {
				updates["offer_approval_status"] = models.OfferApprovalPending
				updates["offer_reviewed_by"] = nil
				updates["offer_review_remark"] = nil
				updates["offer_reviewed_at"] = nil
			}
		case models.DocumentTypeCompletion:
			updates["completion_doc_path"] = doc.StoragePath
		}
		if len(updates) > 0 {
			if err := tx.Model(&models.Internship{}).
				Where("id = ? AND status = ?", doc.InternshipID, models.RecordStatusActive).
				Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *gormDocumentRepository) FindByIDAndInternship(docID, internshipID uint64) (*models.InternshipDocument, error) {
	var doc models.InternshipDocument
	err := r.db.Where("id = ? AND internship_id = ? AND status = ?", docID, internshipID, models.RecordStatusActive).
		First(&doc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDocumentNotFound
		}
		return nil, err
	}
	return &doc, nil
}

func (r *gormDocumentRepository) ListByInternship(internshipID uint64) ([]models.InternshipDocument, error) {
	docs := make([]models.InternshipDocument, 0)
	err := r.db.Where("internship_id = ? AND status = ?", internshipID, models.RecordStatusActive).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}
