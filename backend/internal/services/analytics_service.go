package services

import (
	"bytes"
	"encoding/csv"
	"fmt"

	"interntrack-backend/internal/repositories"
)

// AnalyticsService provides real database-backed dashboard statistics and reports.
type AnalyticsService interface {
	GetAdminDashboard() (*repositories.AdminDashboardStats, error)
	GetStudentDashboard(studentID uint64) (*repositories.StudentDashboardStats, error)
	GetMentorDashboard(mentorID uint64) (*repositories.MentorDashboardStats, error)
	GetAdminReports(page, pageSize int) (*repositories.AdminReports, error)
	ExportInternshipsCSV() ([]byte, error)
}

type analyticsService struct {
	analyticsRepo  repositories.AnalyticsRepository
	internshipRepo repositories.InternshipRepository
}

// NewAnalyticsService creates an AnalyticsService with analytics and internship repositories.
func NewAnalyticsService(analyticsRepo repositories.AnalyticsRepository, internshipRepo repositories.InternshipRepository) AnalyticsService {
	return &analyticsService{
		analyticsRepo:  analyticsRepo,
		internshipRepo: internshipRepo,
	}
}

func (s *analyticsService) GetAdminDashboard() (*repositories.AdminDashboardStats, error) {
	return s.analyticsRepo.GetAdminDashboardStats()
}

func (s *analyticsService) GetStudentDashboard(studentID uint64) (*repositories.StudentDashboardStats, error) {
	return s.analyticsRepo.GetStudentDashboardStats(studentID)
}

func (s *analyticsService) GetMentorDashboard(mentorID uint64) (*repositories.MentorDashboardStats, error) {
	return s.analyticsRepo.GetMentorDashboardStats(mentorID)
}

func (s *analyticsService) GetAdminReports(page, pageSize int) (*repositories.AdminReports, error) {
	return s.analyticsRepo.GetAdminReports(page, pageSize)
}

func (s *analyticsService) ExportInternshipsCSV() ([]byte, error) {
	items, _, err := s.internshipRepo.ListAllAdmin(repositories.InternshipFilter{
		Page:     1,
		PageSize: 100,
	})
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"ID", "Student", "Company", "Role", "Status", "Start Date", "End Date"})

	for _, item := range items {
		studentName := ""
		if item.Student != nil {
			studentName = item.Student.Name
		}
		companyName := ""
		if item.Company != nil {
			companyName = item.Company.Name
		}
		startDate := ""
		if item.StartDate != nil {
			startDate = item.StartDate.Format("2006-01-02")
		}
		endDate := ""
		if item.EndDate != nil {
			endDate = item.EndDate.Format("2006-01-02")
		}
		_ = w.Write([]string{
			fmt.Sprintf("%d", item.ID),
			studentName,
			companyName,
			item.RoleTitle,
			item.LifecycleStatus,
			startDate,
			endDate,
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
