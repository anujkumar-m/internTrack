package repositories

import (
	"errors"
	"strings"

	"interntrack-backend/internal/models"

	"gorm.io/gorm"
)

var ErrCompanyNotFound = errors.New("company not found")

// CompanyFilter defines query filters for listing companies in the admin directory.
type CompanyFilter struct {
	Search   string
	IsActive *bool
	Page     int
	PageSize int
}

// CompanyRepository defines persistence operations for approved companies.
type CompanyRepository interface {
	ListActive() ([]models.Company, error)
	ListAll(filter CompanyFilter) ([]models.Company, int64, error)
	FindByID(id uint64) (*models.Company, error)
	FindByName(name string) (*models.Company, error)
	Create(company *models.Company) error
	Update(company *models.Company) error
}

type gormCompanyRepository struct {
	db *gorm.DB
}

// NewCompanyRepository creates a GORM-backed CompanyRepository.
func NewCompanyRepository(db *gorm.DB) CompanyRepository {
	return &gormCompanyRepository{db: db}
}

func (r *gormCompanyRepository) ListActive() ([]models.Company, error) {
	var companies []models.Company
	err := r.db.
		Where("is_active = ? AND status = ?", true, models.RecordStatusActive).
		Order("name ASC").
		Find(&companies).Error
	return companies, err
}

func (r *gormCompanyRepository) ListAll(filter CompanyFilter) ([]models.Company, int64, error) {
	query := r.db.Model(&models.Company{}).Where("status = ?", models.RecordStatusActive)

	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		query = query.Where("(name LIKE ? OR location LIKE ?)", like, like)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var companies []models.Company
	err := query.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&companies).Error
	return companies, total, err
}

func (r *gormCompanyRepository) FindByID(id uint64) (*models.Company, error) {
	var company models.Company
	err := r.db.Where("id = ? AND status = ?", id, models.RecordStatusActive).First(&company).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCompanyNotFound
		}
		return nil, err
	}
	return &company, nil
}

func (r *gormCompanyRepository) FindByName(name string) (*models.Company, error) {
	var company models.Company
	err := r.db.Where("LOWER(name) = LOWER(?) AND status = ?", strings.TrimSpace(name), models.RecordStatusActive).First(&company).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCompanyNotFound
		}
		return nil, err
	}
	return &company, nil
}

func (r *gormCompanyRepository) Create(company *models.Company) error {
	return r.db.Create(company).Error
}

func (r *gormCompanyRepository) Update(company *models.Company) error {
	return r.db.Save(company).Error
}
