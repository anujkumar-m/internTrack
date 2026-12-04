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

// CompanyHandler handles approved company endpoints.
type CompanyHandler struct {
	companyService services.CompanyService
}

// NewCompanyHandler creates a CompanyHandler with the given CompanyService.
func NewCompanyHandler(companyService services.CompanyService) *CompanyHandler {
	return &CompanyHandler{companyService: companyService}
}

// ListActive returns only active, approved companies for authenticated users.
func (h *CompanyHandler) ListActive(c *gin.Context) {
	companies, err := h.companyService.ListActiveCompanies()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve active companies", "INTERNAL_ERROR")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Active companies retrieved", companies)
}

// AdminList returns the company directory for administrators with optional filters.
func (h *CompanyHandler) AdminList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var isActivePtr *bool
	if rawActive := c.Query("is_active"); rawActive != "" {
		parsed, err := strconv.ParseBool(rawActive)
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid is_active filter; must be true or false", "BAD_REQUEST")
			return
		}
		isActivePtr = &parsed
	}

	companies, total, err := h.companyService.ListAdminCompanies(repositories.CompanyFilter{
		Search:   c.Query("search"),
		IsActive: isActivePtr,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve companies", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Companies retrieved", gin.H{
		"items":     companies,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// AdminGet returns a single company by ID for administrators.
func (h *CompanyHandler) AdminGet(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	company, err := h.companyService.GetCompanyByID(id)
	if err != nil {
		if errors.Is(err, repositories.ErrCompanyNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Company not found", "NOT_FOUND")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve company", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Company retrieved", company)
}

// AdminCreate creates a new approved company.
func (h *CompanyHandler) AdminCreate(c *gin.Context) {
	var input services.CompanyInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid company details: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	company, err := h.companyService.CreateCompany(input)
	if err != nil {
		if errors.Is(err, services.ErrDuplicateCompany) {
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create company", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Company created successfully", company)
}

// AdminUpdate updates permitted fields of an existing company.
func (h *CompanyHandler) AdminUpdate(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	var input services.CompanyInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid company details: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	company, err := h.companyService.UpdateCompany(id, input)
	if err != nil {
		if errors.Is(err, repositories.ErrCompanyNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Company not found", "NOT_FOUND")
			return
		}
		if errors.Is(err, services.ErrDuplicateCompany) {
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update company", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Company updated successfully", company)
}

// AdminToggleStatus activates or deactivates a company.
func (h *CompanyHandler) AdminToggleStatus(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	var input services.CompanyStatusInput
	if err := c.ShouldBindJSON(&input); err != nil || input.IsActive == nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "is_active boolean is required", "VALIDATION_ERROR")
		return
	}

	company, err := h.companyService.SetCompanyActiveStatus(id, *input.IsActive)
	if err != nil {
		if errors.Is(err, repositories.ErrCompanyNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Company not found", "NOT_FOUND")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update company status", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Company status updated successfully", company)
}
