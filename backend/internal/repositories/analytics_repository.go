package repositories

import (
	"interntrack-backend/internal/models"

	"gorm.io/gorm"
)

// StatusCount represents count per lifecycle_status.
type StatusCount struct {
	LifecycleStatus string `json:"lifecycle_status"`
	Count           int64  `json:"count"`
}

// CompanyStat represents internship counts per company.
type CompanyStat struct {
	CompanyID   uint64 `json:"company_id"`
	CompanyName string `json:"company_name"`
	Count       int64  `json:"count"`
}

// StudentProgressSummary represents aggregated progress for a student.
type StudentProgressSummary struct {
	StudentID       uint64 `json:"student_id"`
	StudentName     string `json:"student_name"`
	RollNumber      string `json:"roll_number"`
	TotalInternship int64  `json:"total_internships"`
	CompletedCount  int64  `json:"completed_count"`
	LogsSubmitted   int64  `json:"logs_submitted"`
	LogsApproved    int64  `json:"logs_approved"`
}

// AdminDashboardStats holds live database counts for the admin dashboard.
type AdminDashboardStats struct {
	TotalStudents        int64               `json:"total_students"`
	TotalMentors         int64               `json:"total_mentors"`
	ActiveCompanies      int64               `json:"active_companies"`
	TotalInternships     int64               `json:"total_internships"`
	ActiveInternships    int64               `json:"active_internships"`
	CompletedInternships int64               `json:"completed_internships"`
	CancelledInternships int64               `json:"cancelled_internships"`
	PendingWeeklyLogs    int64               `json:"pending_weekly_logs"`
	RecentInternships    []models.Internship `json:"recent_internships"`
}

// StudentDashboardStats holds live database counts for a student's dashboard.
type StudentDashboardStats struct {
	TotalInternships  int64               `json:"total_internships"`
	InProgress        int64               `json:"in_progress"`
	Completed         int64               `json:"completed"`
	PendingLogs       int64               `json:"pending_logs"`
	StatusBreakdown   []StatusCount       `json:"status_breakdown"`
	RecentInternships []models.Internship `json:"recent_internships"`
	RecentFeedback    []models.WeeklyLog  `json:"recent_feedback"`
}

// MentorDashboardStats holds live database counts for a mentor's dashboard.
type MentorDashboardStats struct {
	AssignedStudents     int64              `json:"assigned_students"`
	ActiveInternships    int64              `json:"active_internships"`
	CompletedInternships int64              `json:"completed_internships"`
	PendingReviews       int64              `json:"pending_reviews"`
	PendingLogs          []models.WeeklyLog `json:"pending_logs"`
	RecentReviews        []models.WeeklyLog `json:"recent_reviews"`
}

// AdminReports holds aggregated reporting data for administrators.
type AdminReports struct {
	StatusDistribution   []StatusCount            `json:"status_distribution"`
	TotalInternships     int64                    `json:"total_internships"`
	CompletedInternships int64                    `json:"completed_internships"`
	InProgress           int64                    `json:"in_progress"`
	CancelledInternships int64                    `json:"cancelled_internships"`
	CompanyDistribution  []CompanyStat            `json:"company_distribution"`
	StudentProgress      []StudentProgressSummary `json:"student_progress"`
	TotalStudents        int64                    `json:"total_students"`
	Page                 int                      `json:"page"`
	PageSize             int                      `json:"page_size"`
}

// AnalyticsRepository defines database aggregation queries for dashboards and reports.
type AnalyticsRepository interface {
	GetAdminDashboardStats() (*AdminDashboardStats, error)
	GetStudentDashboardStats(studentID uint64) (*StudentDashboardStats, error)
	GetMentorDashboardStats(mentorID uint64) (*MentorDashboardStats, error)
	GetAdminReports(page, pageSize int) (*AdminReports, error)
}

type gormAnalyticsRepository struct {
	db *gorm.DB
}

// NewAnalyticsRepository creates a GORM-backed AnalyticsRepository.
func NewAnalyticsRepository(db *gorm.DB) AnalyticsRepository {
	return &gormAnalyticsRepository{db: db}
}

func (r *gormAnalyticsRepository) GetAdminDashboardStats() (*AdminDashboardStats, error) {
	var stats AdminDashboardStats

	if err := r.db.Model(&models.User{}).Where("role = ? AND status = ? AND is_active = ?", models.RoleStudent, models.RecordStatusActive, true).Count(&stats.TotalStudents).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.User{}).Where("role = ? AND status = ? AND is_active = ?", models.RoleMentor, models.RecordStatusActive, true).Count(&stats.TotalMentors).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.Company{}).Where("is_active = ? AND status = ?", true, models.RecordStatusActive).Count(&stats.ActiveCompanies).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.Internship{}).Where("status = ?", models.RecordStatusActive).Count(&stats.TotalInternships).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.Internship{}).Where("status = ? AND lifecycle_status IN ?", models.RecordStatusActive, []string{models.LifecycleDraft, models.LifecycleApplied, models.LifecycleOffered, models.LifecycleJoined}).Count(&stats.ActiveInternships).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.Internship{}).Where("status = ? AND lifecycle_status = ?", models.RecordStatusActive, models.LifecycleCompleted).Count(&stats.CompletedInternships).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.Internship{}).Where("status = ? AND lifecycle_status = ?", models.RecordStatusActive, models.LifecycleCancelled).Count(&stats.CancelledInternships).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.WeeklyLog{}).Where("status = ? AND review_status = ?", models.RecordStatusActive, models.LogStatusSubmitted).Count(&stats.PendingWeeklyLogs).Error; err != nil {
		return nil, err
	}
	if err := r.db.Preload("Company").Preload("Student").Where("status = ?", models.RecordStatusActive).Order("updated_at DESC").Limit(5).Find(&stats.RecentInternships).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}

func (r *gormAnalyticsRepository) GetStudentDashboardStats(studentID uint64) (*StudentDashboardStats, error) {
	var stats StudentDashboardStats

	if err := r.db.Model(&models.Internship{}).Where("student_id = ? AND status = ?", studentID, models.RecordStatusActive).Count(&stats.TotalInternships).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.Internship{}).Where("student_id = ? AND status = ? AND lifecycle_status IN ?", studentID, models.RecordStatusActive, []string{models.LifecycleApplied, models.LifecycleOffered, models.LifecycleJoined}).Count(&stats.InProgress).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.Internship{}).Where("student_id = ? AND status = ? AND lifecycle_status = ?", studentID, models.RecordStatusActive, models.LifecycleCompleted).Count(&stats.Completed).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.WeeklyLog{}).Where("student_id = ? AND status = ? AND review_status = ?", studentID, models.RecordStatusActive, models.LogStatusSubmitted).Count(&stats.PendingLogs).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.Internship{}).
		Select("lifecycle_status, COUNT(*) as count").
		Where("student_id = ? AND status = ?", studentID, models.RecordStatusActive).
		Group("lifecycle_status").
		Scan(&stats.StatusBreakdown).Error; err != nil {
		return nil, err
	}
	if err := r.db.Preload("Company").Where("student_id = ? AND status = ?", studentID, models.RecordStatusActive).Order("updated_at DESC").Limit(5).Find(&stats.RecentInternships).Error; err != nil {
		return nil, err
	}
	if err := r.db.Where("student_id = ? AND status = ? AND review_status IN ?", studentID, models.RecordStatusActive, []string{models.LogStatusApproved, models.LogStatusRejected}).
		Order("reviewed_at DESC").Limit(5).Find(&stats.RecentFeedback).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}

func (r *gormAnalyticsRepository) GetMentorDashboardStats(mentorID uint64) (*MentorDashboardStats, error) {
	var stats MentorDashboardStats

	if err := r.db.Model(&models.MentorMapping{}).Where("mentor_id = ? AND status = ?", mentorID, models.RecordStatusActive).Count(&stats.AssignedStudents).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.Internship{}).
		Joins("INNER JOIN mentor_mappings ON mentor_mappings.student_id = internships.student_id").
		Where("mentor_mappings.mentor_id = ? AND mentor_mappings.status = ? AND internships.status = ? AND internships.lifecycle_status IN ?",
			mentorID, models.RecordStatusActive, models.RecordStatusActive, []string{models.LifecycleDraft, models.LifecycleApplied, models.LifecycleOffered, models.LifecycleJoined}).
		Count(&stats.ActiveInternships).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.Internship{}).
		Joins("INNER JOIN mentor_mappings ON mentor_mappings.student_id = internships.student_id").
		Where("mentor_mappings.mentor_id = ? AND mentor_mappings.status = ? AND internships.status = ? AND internships.lifecycle_status = ?",
			mentorID, models.RecordStatusActive, models.RecordStatusActive, models.LifecycleCompleted).
		Count(&stats.CompletedInternships).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.WeeklyLog{}).
		Joins("INNER JOIN mentor_mappings ON mentor_mappings.student_id = weekly_logs.student_id").
		Where("mentor_mappings.mentor_id = ? AND mentor_mappings.status = ? AND weekly_logs.status = ? AND weekly_logs.review_status = ?",
			mentorID, models.RecordStatusActive, models.RecordStatusActive, models.LogStatusSubmitted).
		Count(&stats.PendingReviews).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&models.WeeklyLog{}).
		Joins("INNER JOIN mentor_mappings ON mentor_mappings.student_id = weekly_logs.student_id").
		Preload("Student").Preload("Internship").Preload("Internship.Company").
		Where("mentor_mappings.mentor_id = ? AND mentor_mappings.status = ? AND weekly_logs.status = ? AND weekly_logs.review_status = ?",
			mentorID, models.RecordStatusActive, models.RecordStatusActive, models.LogStatusSubmitted).
		Order("weekly_logs.submitted_at ASC").Limit(5).Find(&stats.PendingLogs).Error; err != nil {
		return nil, err
	}
	if err := r.db.Preload("Student").Where("reviewed_by = ? AND status = ?", mentorID, models.RecordStatusActive).
		Order("reviewed_at DESC").Limit(5).Find(&stats.RecentReviews).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}

func (r *gormAnalyticsRepository) GetAdminReports(page, pageSize int) (*AdminReports, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	reports := &AdminReports{
		Page:     page,
		PageSize: pageSize,
	}

	if err := r.db.Model(&models.Internship{}).
		Select("lifecycle_status, COUNT(*) as count").
		Where("status = ?", models.RecordStatusActive).
		Group("lifecycle_status").
		Scan(&reports.StatusDistribution).Error; err != nil {
		return nil, err
	}

	for _, sc := range reports.StatusDistribution {
		reports.TotalInternships += sc.Count
		switch sc.LifecycleStatus {
		case models.LifecycleCompleted:
			reports.CompletedInternships = sc.Count
		case models.LifecycleCancelled:
			reports.CancelledInternships = sc.Count
		default:
			reports.InProgress += sc.Count
		}
	}

	if err := r.db.Table("internships").
		Select("internships.company_id, companies.name as company_name, COUNT(*) as count").
		Joins("INNER JOIN companies ON companies.id = internships.company_id").
		Where("internships.status = ? AND companies.status = ?", models.RecordStatusActive, models.RecordStatusActive).
		Group("internships.company_id, companies.name").
		Order("count DESC").
		Limit(20).
		Scan(&reports.CompanyDistribution).Error; err != nil {
		return nil, err
	}

	if err := r.db.Model(&models.User{}).Where("role = ? AND status = ?", models.RoleStudent, models.RecordStatusActive).
		Count(&reports.TotalStudents).Error; err != nil {
		return nil, err
	}

	if err := r.db.Table("users").
		Select(`users.id as student_id, users.name as student_name, COALESCE(users.roll_number, '') as roll_number,
			COUNT(DISTINCT internships.id) as total_internships,
			COUNT(DISTINCT CASE WHEN internships.lifecycle_status = 'completed' THEN internships.id END) as completed_count,
			COUNT(DISTINCT weekly_logs.id) as logs_submitted,
			COUNT(DISTINCT CASE WHEN weekly_logs.review_status = 'approved' THEN weekly_logs.id END) as logs_approved`).
		Joins("LEFT JOIN internships ON internships.student_id = users.id AND internships.status = ?", models.RecordStatusActive).
		Joins("LEFT JOIN weekly_logs ON weekly_logs.student_id = users.id AND weekly_logs.status = ?", models.RecordStatusActive).
		Where("users.role = ? AND users.status = ?", models.RoleStudent, models.RecordStatusActive).
		Group("users.id, users.name, users.roll_number").
		Order("users.name ASC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Scan(&reports.StudentProgress).Error; err != nil {
		return nil, err
	}

	return reports, nil
}
