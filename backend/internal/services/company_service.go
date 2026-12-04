package services

import (
	"errors"
	"strings"

	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
)

var ErrDuplicateCompany = errors.New("a company with this name already exists")

// CompanyInput holds permitted fields for creating or updating a company.
type CompanyInput struct {
	Name           string  `json:"name" binding:"required,min=2,max=200"`
	Website        *string `json:"website" binding:"omitempty,url,max=255"`
	Location       *string `json:"location" binding:"omitempty,max=200"`
	Description    *string `json:"description" binding:"omitempty,max=2000"`
	ContactDetails *string `json:"contact_details" binding:"omitempty,max=255"`
}

// CompanyStatusInput holds the payload for activating or deactivating a company.
type CompanyStatusInput struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

// CompanyService defines business operations for approved company management.
type CompanyService interface {
	ListActiveCompanies() ([]models.Company, error)
	ListAdminCompanies(filter repositories.CompanyFilter) ([]models.Company, int64, error)
	GetCompanyByID(id uint64) (*models.Company, error)
	CreateCompany(input CompanyInput) (*models.Company, error)
	UpdateCompany(id uint64, input CompanyInput) (*models.Company, error)
	SetCompanyActiveStatus(id uint64, isActive bool) (*models.Company, error)
}

type companyService struct {
	repo repositories.CompanyRepository
}

// NewCompanyService creates a CompanyService backed by CompanyRepository.
func NewCompanyService(repo repositories.CompanyRepository) CompanyService {
	return &companyService{repo: repo}
}

func (s *companyService) ListActiveCompanies() ([]models.Company, error) {
	return s.repo.ListActive()
}

func (s *companyService) ListAdminCompanies(filter repositories.CompanyFilter) ([]models.Company, int64, error) {
	return s.repo.ListAll(filter)
}

func (s *companyService) GetCompanyByID(id uint64) (*models.Company, error) {
	return s.repo.FindByID(id)
}

func (s *companyService) CreateCompany(input CompanyInput) (*models.Company, error) {
	name := strings.TrimSpace(input.Name)
	existing, err := s.repo.FindByName(name)
	if err == nil && existing != nil {
		return nil, ErrDuplicateCompany
	}
	if err != nil && !errors.Is(err, repositories.ErrCompanyNotFound) {
		return nil, err
	}

	company := &models.Company{
		Name:           name,
		Website:        trimOptional(input.Website),
		Location:       trimOptional(input.Location),
		Description:    trimOptional(input.Description),
		ContactDetails: trimOptional(input.ContactDetails),
		IsActive:       true,
		Status:         models.RecordStatusActive,
	}

	if err := s.repo.Create(company); err != nil {
		return nil, err
	}
	return company, nil
}

func (s *companyService) UpdateCompany(id uint64, input CompanyInput) (*models.Company, error) {
	company, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(input.Name)
	existing, err := s.repo.FindByName(name)
	if err == nil && existing != nil && existing.ID != company.ID {
		return nil, ErrDuplicateCompany
	}
	if err != nil && !errors.Is(err, repositories.ErrCompanyNotFound) {
		return nil, err
	}

	company.Name = name
	company.Website = trimOptional(input.Website)
	company.Location = trimOptional(input.Location)
	company.Description = trimOptional(input.Description)
	company.ContactDetails = trimOptional(input.ContactDetails)

	if err := s.repo.Update(company); err != nil {
		return nil, err
	}
	return company, nil
}

func (s *companyService) SetCompanyActiveStatus(id uint64, isActive bool) (*models.Company, error) {
	company, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	company.IsActive = isActive
	if err := s.repo.Update(company); err != nil {
		return nil, err
	}
	return company, nil
}

func trimOptional(val *string) *string {
	if val == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*val)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
