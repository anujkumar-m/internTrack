package services

import (
	"errors"
	"mime/multipart"
	"path/filepath"
	"strings"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/utils"
)

var ErrInvalidDocumentType = errors.New("invalid document type; must be offer or completion")

// DocumentService handles authorized upload and download of private internship documents.
type DocumentService interface {
	UploadDocument(internshipID, studentID uint64, docType string, file *multipart.FileHeader) (*models.InternshipDocument, error)
	ListDocuments(internshipID, callerID uint64, callerRole string) ([]models.InternshipDocument, error)
	GetDocumentForDownload(internshipID, docID, callerID uint64, callerRole string) (*models.InternshipDocument, string, error)
}

type documentService struct {
	docRepo        repositories.DocumentRepository
	internshipRepo repositories.InternshipRepository
	mappingRepo    repositories.MentorMappingRepository
	uploadDir      string
	maxUploadSize  int64
}

// NewDocumentService creates a DocumentService with repository access and upload constraints.
func NewDocumentService(
	docRepo repositories.DocumentRepository,
	internshipRepo repositories.InternshipRepository,
	mappingRepo repositories.MentorMappingRepository,
	uploadDir string,
	maxUploadSize int64,
) DocumentService {
	return &documentService{
		docRepo:        docRepo,
		internshipRepo: internshipRepo,
		mappingRepo:    mappingRepo,
		uploadDir:      uploadDir,
		maxUploadSize:  maxUploadSize,
	}
}

func (s *documentService) UploadDocument(internshipID, studentID uint64, docType string, file *multipart.FileHeader) (*models.InternshipDocument, error) {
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

	saved, err := utils.SavePrivateDocumentDetailed(file, s.uploadDir, subDir, s.maxUploadSize)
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

func (s *documentService) GetDocumentForDownload(internshipID, docID, callerID uint64, callerRole string) (*models.InternshipDocument, string, error) {
	if err := s.authorizeInternshipRead(internshipID, callerID, callerRole); err != nil {
		return nil, "", err
	}

	doc, err := s.docRepo.FindByIDAndInternship(docID, internshipID)
	if err != nil {
		return nil, "", err
	}

	absBase, err := filepath.Abs(s.uploadDir)
	if err != nil {
		return nil, "", err
	}
	fullPath := filepath.Clean(filepath.Join(absBase, filepath.FromSlash(doc.StoragePath)))
	if !strings.HasPrefix(fullPath, absBase+string(filepath.Separator)) {
		return nil, "", repositories.ErrDocumentNotFound
	}

	return doc, fullPath, nil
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
