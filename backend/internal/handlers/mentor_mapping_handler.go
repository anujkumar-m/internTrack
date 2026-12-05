package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// MentorMappingHandler handles admin mentor-student assignment endpoints.
type MentorMappingHandler struct {
	mappingService services.MentorMappingService
}

// NewMentorMappingHandler creates a MentorMappingHandler with the given MentorMappingService.
func NewMentorMappingHandler(mappingService services.MentorMappingService) *MentorMappingHandler {
	return &MentorMappingHandler{mappingService: mappingService}
}

// List handles GET /api/v1/admin/mentor-mappings.
func (h *MentorMappingHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	items, total, err := h.mappingService.ListMappings(page, pageSize)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve mentor mappings", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Mentor mappings retrieved", gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ListOfferedUnassigned handles GET /api/v1/admin/mentor-mappings/unassigned-offered.
func (h *MentorMappingHandler) ListOfferedUnassigned(c *gin.Context) {
	items, err := h.mappingService.ListOfferedUnassigned()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve offered unassigned students", "INTERNAL_ERROR")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Offered unassigned students retrieved", items)
}

// Create handles POST /api/v1/admin/mentor-mappings.
func (h *MentorMappingHandler) Create(c *gin.Context) {
	adminID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.MentorMappingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid mentor mapping payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	mapping, err := h.mappingService.CreateMapping(adminID, input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrDuplicateActiveMapping):
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT")
		case errors.Is(err, services.ErrInvalidMentorAccount),
			errors.Is(err, services.ErrInvalidStudentAccount),
			errors.Is(err, services.ErrStudentNotOffered):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create mentor mapping", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Mentor assigned successfully", mapping)
}

// Update handles PUT /api/v1/admin/mentor-mappings/:id.
func (h *MentorMappingHandler) Update(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	adminID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.MentorMappingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid mentor mapping payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	mapping, err := h.mappingService.UpdateMapping(id, adminID, input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrMappingNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Mentor mapping not found", "NOT_FOUND")
		case errors.Is(err, repositories.ErrDuplicateActiveMapping):
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT")
		case errors.Is(err, services.ErrInvalidMentorAccount),
			errors.Is(err, services.ErrInvalidStudentAccount),
			errors.Is(err, services.ErrStudentNotOffered):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update mentor mapping", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Mentor mapping updated successfully", mapping)
}

// Delete handles DELETE /api/v1/admin/mentor-mappings/:id.
func (h *MentorMappingHandler) Delete(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	if err := h.mappingService.DeleteMapping(id); err != nil {
		if errors.Is(err, repositories.ErrMappingNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Mentor mapping not found", "NOT_FOUND")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to deactivate mentor mapping", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Mentor mapping deactivated successfully", nil)
}
