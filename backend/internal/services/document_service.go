package services

import (
	"context"
	"errors"
	"io"
	"mime/multipart"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/utils"
)

var ErrInvalidDocumentType = errors.New("invalid document type; must be offer or completion")

// DocumentService handles authorized upload and download of private internship documents.
type DocumentService interface {
	UploadDocument(ctx context.Context, internshipID, studentID uint64, docType string, file *multipart.FileHeader) (*models.InternshipDocument, error)
	ListDocuments(internshipID, callerID uint64, callerRole string) ([]models.InternshipDocument, error)
	GetDocumentForDownload(ctx context.Context, internshipID, docID, callerID uint64, callerRole string) (*models.InternshipDocument, io.ReadCloser, string, int64, error)
}

type documentService struct {
	docRepo        repositories.DocumentRepository
	internshipRepo repositories.InternshipRepository
	mappingRepo    repositories.MentorMappingRepository
	storage        utils.DocumentStorage
}

// NewDocumentService creates a DocumentService with repository access and remote object storage.
func NewDocumentService(
	docRepo repositories.DocumentRepository,
	internshipRepo repositories.InternshipRepository,
	mappingRepo repositories.MentorMappingRepository,
	storage utils.DocumentStorage,
) DocumentService {
	return &documentService{
		docRepo:        docRepo,
		internshipRepo: internshipRepo,
		mappingRepo:    mappingRepo,
		storage:        storage,
	}
}

func (s *documentService) UploadDocument(ctx context.Context, internshipID, studentID uint64, docType string, file *multipart.FileHeader) (*models.InternshipDocument, error) {
	var subDir string
	switch docType {
	case models.DocumentTypeOffer:
		subDir = "offers"
	case models.DocumentTypeCompletion:
		subDir = "completion"
	default:
		return nil, ErrInvalidDocumentType
	}

	internship, err := s.internshipRepo.FindByID(internshipID)
	if err != nil {
		return nil, err
	}
	if internship.StudentID != studentID {
		return nil, ErrForbiddenAccess
	}

	saved, err := s.storage.Upload(ctx, file, subDir)
	if err != nil {
		return nil, err
	}

	doc := &models.InternshipDocument{
		InternshipID:     internship.ID,
		StudentID:        studentID,
		DocumentType:     docType,
		OriginalFilename: saved.OriginalFilename,
		StoredFilename:   saved.StoredFilename,
		StoragePath:      saved.StoragePath,
		MimeType:         saved.MimeType,
		FileSize:         saved.FileSize,
		UploadedBy:       studentID,
		Status:           models.RecordStatusActive,
	}

	if err := s.docRepo.Create(doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *documentService) ListDocuments(internshipID, callerID uint64, callerRole string) ([]models.InternshipDocument, error) {
	if err := s.authorizeInternshipRead(internshipID, callerID, callerRole); err != nil {
		return nil, err
	}
	return s.docRepo.ListByInternship(internshipID)
}

func (s *documentService) GetDocumentForDownload(ctx context.Context, internshipID, docID, callerID uint64, callerRole string) (*models.InternshipDocument, io.ReadCloser, string, int64, error) {
	if err := s.authorizeInternshipRead(internshipID, callerID, callerRole); err != nil {
		return nil, nil, "", 0, err
	}

	doc, err := s.docRepo.FindByIDAndInternship(docID, internshipID)
	if err != nil {
		return nil, nil, "", 0, err
	}

	stream, contentType, contentLength, err := s.storage.Download(ctx, doc.StoragePath)
	if err != nil {
		return nil, nil, "", 0, err
	}

	return doc, stream, contentType, contentLength, nil
}

func (s *documentService) authorizeInternshipRead(internshipID, callerID uint64, callerRole string) error {
	internship, err := s.internshipRepo.FindByID(internshipID)
	if err != nil {
		return err
	}

	switch callerRole {
	case models.RoleAdmin:
		return nil
	case models.RoleStudent:
		if internship.StudentID != callerID {
			return ErrForbiddenAccess
		}
		return nil
	case models.RoleMentor:
		assigned, err := s.mappingRepo.IsMentorAssignedToStudent(callerID, internship.StudentID)
		if err != nil {
			return err
		}
		if !assigned {
			return ErrForbiddenAccess
		}
		return nil
	default:
		return ErrForbiddenAccess
	}
}
