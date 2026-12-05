package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// DocumentHandler handles private internship document uploads and authorized downloads.
type DocumentHandler struct {
	docService services.DocumentService
}

// NewDocumentHandler creates a DocumentHandler with the given DocumentService.
func NewDocumentHandler(docService services.DocumentService) *DocumentHandler {
	return &DocumentHandler{docService: docService}
}

// UploadOffer handles POST /api/v1/internships/:id/offer-document.
func (h *DocumentHandler) UploadOffer(c *gin.Context) {
	h.uploadByType(c, models.DocumentTypeOffer)
}

// UploadCompletion handles POST /api/v1/internships/:id/completion-document.
func (h *DocumentHandler) UploadCompletion(c *gin.Context) {
	h.uploadByType(c, models.DocumentTypeCompletion)
}

func (h *DocumentHandler) uploadByType(c *gin.Context, docType string) {
	internshipID, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	studentID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		// Also accept "document" field name for flexibility with multipart forms.
		file, err = c.FormFile("document")
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Document file is required", "VALIDATION_ERROR")
			return
		}
	}

	doc, err := h.docService.UploadDocument(c.Request.Context(), internshipID, studentID, docType, file)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Internship not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to upload documents for this internship", "FORBIDDEN")
		case errors.Is(err, utils.ErrFileTooLarge),
			errors.Is(err, utils.ErrInvalidFileType),
			errors.Is(err, services.ErrInvalidDocumentType):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		case errors.Is(err, utils.ErrStorageUnavailable):
			slog.Error("Supabase storage upload failed", "internship_id", internshipID, "error", err)
			utils.ErrorResponse(c, http.StatusBadGateway, "Document storage failed; check Supabase Storage configuration and bucket", "STORAGE_ERROR")
		default:
			slog.Error("Document upload failed", "internship_id", internshipID, "error", err)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to upload document", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Document uploaded successfully", doc)
}

// List handles GET /api/v1/internships/:id/documents.
func (h *DocumentHandler) List(c *gin.Context) {
	internshipID, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	callerID, okID := middleware.GetAuthenticatedUserID(c)
	callerRole, okRole := middleware.GetAuthenticatedUserRole(c)
	if !okID || !okRole {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	docs, err := h.docService.ListDocuments(internshipID, callerID, callerRole)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Internship not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to view documents for this internship", "FORBIDDEN")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to list documents", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Documents retrieved", docs)
}

// Download handles GET /api/v1/internships/:id/documents/:documentId.
func (h *DocumentHandler) Download(c *gin.Context) {
	internshipID, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}
	docID, ok := utils.ParsePositiveID(c, "documentId")
	if !ok {
		return
	}

	callerID, okID := middleware.GetAuthenticatedUserID(c)
	callerRole, okRole := middleware.GetAuthenticatedUserRole(c)
	if !okID || !okRole {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	doc, stream, contentType, contentLength, err := h.docService.GetDocumentForDownload(c.Request.Context(), internshipID, docID, callerID, callerRole)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound),
			errors.Is(err, repositories.ErrDocumentNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Document not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to download this document", "FORBIDDEN")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve document", "INTERNAL_ERROR")
		}
		return
	}
	defer stream.Close()

	c.Header("X-Content-Type-Options", "nosniff")
	extraHeaders := map[string]string{
		"Content-Disposition": fmt.Sprintf("attachment; filename=%q", doc.OriginalFilename),
	}
	c.DataFromReader(http.StatusOK, contentLength, contentType, stream, extraHeaders)
}
