package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// InternshipHandler handles internship CRUD and lifecycle transition endpoints.
type InternshipHandler struct {
	internshipService services.InternshipService
	lifecycleService  services.LifecycleService
}

// NewInternshipHandler creates an InternshipHandler with the given services.
func NewInternshipHandler(internshipService services.InternshipService, lifecycleService services.LifecycleService) *InternshipHandler {
	return &InternshipHandler{
		internshipService: internshipService,
		lifecycleService:  lifecycleService,
	}
}

// Create creates a new internship record for the authenticated student.
func (h *InternshipHandler) Create(c *gin.Context) {
	studentID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.InternshipCreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid internship payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	internship, err := h.internshipService.CreateInternship(studentID, input)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrCompanyNotApproved),
			errors.Is(err, services.ErrMissingRequiredDate),
			errors.Is(err, services.ErrInvalidDateFormat),
			errors.Is(err, services.ErrInvalidDateRange):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create internship", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Internship created successfully", internship)
}

// ListMine returns internships belonging to the authenticated student with pagination, search, filters, and sorting.
func (h *InternshipHandler) ListMine(c *gin.Context) {
	studentID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	items, total, err := h.internshipService.ListStudentInternships(studentID, repositories.InternshipFilter{
		Search:          c.Query("search"),
		LifecycleStatus: c.Query("status"),
		SortBy:          c.DefaultQuery("sort_by", "updated_at"),
		SortOrder:       c.DefaultQuery("sort_order", "desc"),
		Page:            page,
		PageSize:        pageSize,
	})
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve internships", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Internships retrieved", gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ListAll handles GET /api/v1/internships for administrators with full filtering.
func (h *InternshipHandler) ListAll(c *gin.Context) {
	callerRole, ok := middleware.GetAuthenticatedUserRole(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	companyID, _ := strconv.ParseUint(c.DefaultQuery("company_id", "0"), 10, 64)
	studentID, _ := strconv.ParseUint(c.DefaultQuery("student_id", "0"), 10, 64)
	mentorID, _ := strconv.ParseUint(c.DefaultQuery("mentor_id", "0"), 10, 64)

	items, total, err := h.internshipService.ListAllInternships(callerRole, repositories.InternshipFilter{
		Search:          c.Query("search"),
		LifecycleStatus: c.Query("status"),
		CompanyID:       companyID,
		StudentID:       studentID,
		MentorID:        mentorID,
		StartDateFrom:   c.Query("start_date"),
		EndDateTo:       c.Query("end_date"),
		Page:            page,
		PageSize:        pageSize,
	})
	if err != nil {
		if errors.Is(err, services.ErrForbiddenAccess) {
			utils.ErrorResponse(c, http.StatusForbidden, "Admin access required", "FORBIDDEN")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve internships", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "All internships retrieved", gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetByID returns internship details after verifying ownership, mentor mapping, or admin role.
func (h *InternshipHandler) GetByID(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	callerID, okID := middleware.GetAuthenticatedUserID(c)
	callerRole, okRole := middleware.GetAuthenticatedUserRole(c)
	if !okID || !okRole {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	internship, err := h.internshipService.GetInternshipDetails(id, callerID, callerRole)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Internship not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to access this internship", "FORBIDDEN")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve internship", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Internship retrieved", internship)
}

// Update updates permitted fields of an internship owned by the authenticated student.
func (h *InternshipHandler) Update(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	studentID, okID := middleware.GetAuthenticatedUserID(c)
	if !okID {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.InternshipUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid internship payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	internship, err := h.internshipService.UpdateInternship(id, studentID, input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Internship not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to update this internship", "FORBIDDEN")
		case errors.Is(err, services.ErrInternshipNotEditable),
			errors.Is(err, services.ErrCompanyNotApproved),
			errors.Is(err, services.ErrMissingRequiredDate),
			errors.Is(err, services.ErrInvalidDateFormat),
			errors.Is(err, services.ErrInvalidDateRange):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update internship", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Internship updated successfully", internship)
}

// Delete soft-deletes an internship (status = '0') according to student/admin policy.
func (h *InternshipHandler) Delete(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	callerID, okID := middleware.GetAuthenticatedUserID(c)
	callerRole, okRole := middleware.GetAuthenticatedUserRole(c)
	if !okID || !okRole {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	err := h.internshipService.DeleteInternship(id, callerID, callerRole)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Internship not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to delete this internship", "FORBIDDEN")
		case errors.Is(err, services.ErrInternshipNotDeletable):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete internship", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Internship deleted successfully", nil)
}

type transitionJSONBody struct {
	Action string `json:"action"`
	Date   string `json:"date"`
	Reason string `json:"reason"`
}

// Transition atomically advances or cancels an internship's lifecycle status.
func (h *InternshipHandler) Transition(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	callerID, okID := middleware.GetAuthenticatedUserID(c)
	callerRole, okRole := middleware.GetAuthenticatedUserRole(c)
	if !okID || !okRole {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.TransitionInput
	contentType := c.ContentType()
	if strings.HasPrefix(contentType, "multipart/form-data") {
		input.Action = c.PostForm("action")
		input.Date = c.PostForm("date")
		input.Reason = c.PostForm("reason")
		file, err := c.FormFile("document")
		if err == nil {
			input.Document = file
		} else if !errors.Is(err, http.ErrMissingFile) {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid uploaded document", "BAD_REQUEST")
			return
		}
	} else {
		var body transitionJSONBody
		if err := c.ShouldBindJSON(&body); err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid transition payload", "VALIDATION_ERROR")
			return
		}
		input.Action = body.Action
		input.Date = body.Date
		input.Reason = body.Reason
	}

	updated, err := h.lifecycleService.Transition(id, callerID, callerRole, input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Internship not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to transition this internship", "FORBIDDEN")
		case errors.Is(err, repositories.ErrTransitionConflict):
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT")
		case errors.Is(err, services.ErrInvalidAction),
			errors.Is(err, services.ErrInvalidTransition),
			errors.Is(err, services.ErrMissingRequiredDate),
			errors.Is(err, services.ErrInvalidDateFormat),
			errors.Is(err, services.ErrMissingOfferDocument),
			errors.Is(err, services.ErrMissingCompletionDocument),
			errors.Is(err, services.ErrCancellationReasonRequired),
			errors.Is(err, services.ErrIncompleteWeeklyLogs),
			errors.Is(err, services.ErrOfferApprovalRequired),
			errors.Is(err, utils.ErrFileTooLarge),
			errors.Is(err, utils.ErrInvalidFileType):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		case errors.Is(err, utils.ErrStorageUnavailable):
			slog.Error("Supabase storage error during transition", "internship_id", id, "error", err)
			utils.ErrorResponse(c, http.StatusBadGateway, "Document storage failed; check Supabase Storage configuration and bucket", "STORAGE_ERROR")
		default:
			slog.Error("Lifecycle transition failed", "internship_id", id, "error", err)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to transition internship status", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Internship status updated successfully", updated)
}

// AdminReviewOffer handles POST /api/v1/admin/internships/:id/offer-review.
func (h *InternshipHandler) AdminReviewOffer(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	adminID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.ReviewLogInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid offer review payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	updated, err := h.lifecycleService.ReviewOffer(id, adminID, input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Internship not found", "NOT_FOUND")
		case errors.Is(err, repositories.ErrTransitionConflict),
			errors.Is(err, services.ErrOfferNotPendingApproval):
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT")
		case errors.Is(err, services.ErrInvalidReviewAction),
			errors.Is(err, services.ErrRejectionRemarkRequired):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			slog.Error("Offer review failed", "internship_id", id, "error", err)
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to review offer letter", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Offer letter reviewed successfully", updated)
}
