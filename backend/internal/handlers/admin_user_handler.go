package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// AdminUserHandler handles administrator user management endpoints.
type AdminUserHandler struct {
	userService services.AdminUserService
}

// NewAdminUserHandler creates an AdminUserHandler with the given AdminUserService.
func NewAdminUserHandler(userService services.AdminUserService) *AdminUserHandler {
	return &AdminUserHandler{userService: userService}
}

// List handles GET /api/v1/admin/users.
func (h *AdminUserHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var isActivePtr *bool
	if raw := c.Query("is_active"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid is_active filter; must be true or false", "BAD_REQUEST")
			return
		}
		isActivePtr = &parsed
	}

	items, total, err := h.userService.ListUsers(repositories.UserFilter{
		Search:   c.Query("search"),
		Role:     c.Query("role"),
		IsActive: isActivePtr,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve users", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Users retrieved", gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// Get handles GET /api/v1/admin/users/:id.
func (h *AdminUserHandler) Get(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	user, err := h.userService.GetUserByID(id)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "User not found", "NOT_FOUND")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve user", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User retrieved", user)
}

// Create handles POST /api/v1/admin/users.
func (h *AdminUserHandler) Create(c *gin.Context) {
	var input services.AdminCreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	user, err := h.userService.CreateUser(input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrDuplicateEmail):
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT")
		case errors.Is(err, services.ErrInvalidUserRole):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "User created successfully", user)
}

// Update handles PUT /api/v1/admin/users/:id.
func (h *AdminUserHandler) Update(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	var input services.AdminUpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user update payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	user, err := h.userService.UpdateUser(id, input)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "User not found", "NOT_FOUND")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User updated successfully", user)
}

// ToggleStatus handles PATCH /api/v1/admin/users/:id/status.
func (h *AdminUserHandler) ToggleStatus(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	var input services.AdminUserStatusInput
	if err := c.ShouldBindJSON(&input); err != nil || input.IsActive == nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "is_active boolean is required", "VALIDATION_ERROR")
		return
	}

	user, err := h.userService.SetUserActiveStatus(id, *input.IsActive)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "User not found", "NOT_FOUND")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user status", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User status updated successfully", user)
}
