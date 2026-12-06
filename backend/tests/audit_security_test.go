package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/routes"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

const testJWTSecret = "interntrack-test-secret-key-32-chars"

// --- In-memory test repositories & storage (faithful to DB constraints & soft-delete rules) ---

type memCompanyRepo struct {
	mu    sync.Mutex
	items map[uint64]*models.Company
}

func (m *memCompanyRepo) Create(c *models.Company) error { return nil }
func (m *memCompanyRepo) FindByID(id uint64) (*models.Company, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.items[id]
	if !ok || c.Status != models.RecordStatusActive {
		return nil, repositories.ErrCompanyNotFound
	}
	copyC := *c
	return &copyC, nil
}
func (m *memCompanyRepo) FindByName(name string) (*models.Company, error) {
	return nil, repositories.ErrCompanyNotFound
}
func (m *memCompanyRepo) ListAll(filter repositories.CompanyFilter) ([]models.Company, int64, error) {
	return nil, 0, nil
}
func (m *memCompanyRepo) ListActive() ([]models.Company, error) {
	return nil, nil
}
func (m *memCompanyRepo) Update(c *models.Company) error           { return nil }
func (m *memCompanyRepo) SetActive(id uint64, isActive bool) error { return nil }

type memInternshipRepo struct {
	mu     sync.Mutex
	nextID uint64
	items  map[uint64]*models.Internship
}

func (m *memInternshipRepo) Create(internship *models.Internship) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	internship.ID = m.nextID
	internship.CreatedAt = time.Now().UTC()
	internship.UpdatedAt = internship.CreatedAt
	copyI := *internship
	m.items[internship.ID] = &copyI
	return nil
}

func (m *memInternshipRepo) FindByID(id uint64) (*models.Internship, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok || item.Status != models.RecordStatusActive {
		return nil, repositories.ErrInternshipNotFound
	}
	copyI := *item
	return &copyI, nil
}

func (m *memInternshipRepo) ListByStudent(studentID uint64, filter repositories.InternshipFilter) ([]models.Internship, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.Internship
	for _, item := range m.items {
		if item.Status != models.RecordStatusActive || item.StudentID != studentID {
			continue
		}
		if filter.LifecycleStatus != "" && item.LifecycleStatus != filter.LifecycleStatus {
			continue
		}
		out = append(out, *item)
	}
	return out, int64(len(out)), nil
}

func (m *memInternshipRepo) ListAllAdmin(filter repositories.InternshipFilter) ([]models.Internship, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.Internship
	for _, item := range m.items {
		if item.Status != models.RecordStatusActive {
			continue
		}
		if filter.LifecycleStatus != "" && item.LifecycleStatus != filter.LifecycleStatus {
			continue
		}
		if filter.CompanyID != 0 && item.CompanyID != filter.CompanyID {
			continue
		}
		out = append(out, *item)
	}
	return out, int64(len(out)), nil
}

func (m *memInternshipRepo) Update(internship *models.Internship) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.items[internship.ID]
	if !ok || existing.Status != models.RecordStatusActive {
		return repositories.ErrInternshipNotFound
	}
	internship.UpdatedAt = time.Now().UTC()
	copyI := *internship
	m.items[internship.ID] = &copyI
	return nil
}

func (m *memInternshipRepo) SoftDelete(id uint64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok || item.Status != models.RecordStatusActive {
		return repositories.ErrInternshipNotFound
	}
	item.Status = models.RecordStatusDeleted
	return nil
}

func (m *memInternshipRepo) TransitionLifecycle(id uint64, expectedStatus string, updates map[string]interface{}) (*models.Internship, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok || item.Status != models.RecordStatusActive {
		return nil, repositories.ErrInternshipNotFound
	}
	if item.LifecycleStatus != expectedStatus {
		return nil, repositories.ErrTransitionConflict
	}
	if v, ok := updates["lifecycle_status"].(string); ok {
		item.LifecycleStatus = v
	}
	if v, ok := updates["offer_approval_status"].(string); ok {
		item.OfferApprovalStatus = v
	}
	if v, ok := updates["offer_letter_path"].(string); ok {
		item.OfferLetterPath = &v
	}
	if v, ok := updates["completion_doc_path"].(string); ok {
		item.CompletionDocPath = &v
	}
	if v, ok := updates["cancellation_reason"].(string); ok {
		item.CancellationReason = &v
	}
	item.UpdatedAt = time.Now().UTC()
	copyI := *item
	return &copyI, nil
}

func (m *memInternshipRepo) ReviewOffer(id uint64, updates map[string]interface{}) (*models.Internship, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok || item.Status != models.RecordStatusActive {
		return nil, repositories.ErrInternshipNotFound
	}
	if item.LifecycleStatus != models.LifecycleOffered || item.OfferApprovalStatus != models.OfferApprovalPending {
		return nil, repositories.ErrTransitionConflict
	}
	if v, ok := updates["offer_approval_status"].(string); ok {
		item.OfferApprovalStatus = v
	}
	copyI := *item
	return &copyI, nil
}

func (m *memInternshipRepo) HasReachedOfferedStatus(studentID uint64) (bool, error) {
	return true, nil
}

type memMappingRepo struct {
	pairs map[uint64]uint64 // studentID -> mentorID
}

func (m *memMappingRepo) Create(mapping *models.MentorMapping) error { return nil }
func (m *memMappingRepo) Update(mapping *models.MentorMapping) error { return nil }
func (m *memMappingRepo) FindByID(id uint64) (*models.MentorMapping, error) {
	return nil, repositories.ErrMappingNotFound
}
func (m *memMappingRepo) FindActiveByStudent(studentID uint64) (*models.MentorMapping, error) {
	return nil, repositories.ErrMappingNotFound
}
func (m *memMappingRepo) ListActive(page, pageSize int) ([]models.MentorMapping, int64, error) {
	return nil, 0, nil
}
func (m *memMappingRepo) ListAssignedStudents(mentorID uint64, search string, page, pageSize int) ([]models.User, int64, error) {
	return nil, 0, nil
}
func (m *memMappingRepo) ListOfferedUnassigned() ([]models.Internship, error) {
	return nil, nil
}
func (m *memMappingRepo) IsMentorAssignedToStudent(mentorID, studentID uint64) (bool, error) {
	assignedMentor, ok := m.pairs[studentID]
	return ok && assignedMentor == mentorID, nil
}
func (m *memMappingRepo) SoftDelete(id uint64) error { return nil }

type memLogRepo struct {
	mu     sync.Mutex
	nextID uint64
	items  map[uint64]*models.WeeklyLog
}

func (m *memLogRepo) Create(log *models.WeeklyLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.items {
		if existing.Status == models.RecordStatusActive && existing.InternshipID == log.InternshipID && existing.WeekNo == log.WeekNo {
			return repositories.ErrDuplicateWeeklyLog
		}
	}
	m.nextID++
	log.ID = m.nextID
	copyL := *log
	m.items[log.ID] = &copyL
	return nil
}

func (m *memLogRepo) FindByID(id uint64) (*models.WeeklyLog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.items[id]
	if !ok || l.Status != models.RecordStatusActive {
		return nil, repositories.ErrWeeklyLogNotFound
	}
	copyL := *l
	return &copyL, nil
}

func (m *memLogRepo) FindActiveByInternshipAndWeek(internshipID uint64, weekNo uint) (*models.WeeklyLog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, l := range m.items {
		if l.Status == models.RecordStatusActive && l.InternshipID == internshipID && l.WeekNo == weekNo {
			copyL := *l
			return &copyL, nil
		}
	}
	return nil, repositories.ErrWeeklyLogNotFound
}

func (m *memLogRepo) ListByInternship(internshipID uint64) ([]models.WeeklyLog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.WeeklyLog
	for _, l := range m.items {
		if l.Status == models.RecordStatusActive && l.InternshipID == internshipID {
			out = append(out, *l)
		}
	}
	return out, nil
}

func (m *memLogRepo) ListPendingByMentor(mentorID uint64) ([]models.WeeklyLog, error) {
	return nil, nil
}

func (m *memLogRepo) ReviewLog(logID uint64, updates map[string]interface{}) (*models.WeeklyLog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.items[logID]
	if !ok || l.Status != models.RecordStatusActive {
		return nil, repositories.ErrWeeklyLogNotFound
	}
	if l.ReviewStatus != models.LogStatusSubmitted {
		return nil, repositories.ErrLogAlreadyReviewed
	}
	if v, ok := updates["review_status"].(string); ok {
		l.ReviewStatus = v
	}
	if v, ok := updates["reviewed_by"].(uint64); ok {
		l.ReviewedBy = &v
	}
	if v, ok := updates["review_remark"].(string); ok {
		l.ReviewRemark = &v
	}
	copyL := *l
	return &copyL, nil
}

func (m *memLogRepo) Update(log *models.WeeklyLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	copyL := *log
	m.items[log.ID] = &copyL
	return nil
}

type memExtRepo struct {
	mu     sync.Mutex
	nextID uint64
	items  []*models.WeeklyLogExtension
}

func (m *memExtRepo) Create(ext *models.WeeklyLogExtension) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	ext.ID = m.nextID
	copyE := *ext
	m.items = append(m.items, &copyE)
	return nil
}

func (m *memExtRepo) FindLatestActive(internshipID uint64, weekNo uint) (*models.WeeklyLogExtension, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.items {
		if e.Status == models.RecordStatusActive && e.InternshipID == internshipID && e.WeekNo == weekNo {
			copyE := *e
			return &copyE, nil
		}
	}
	return nil, repositories.ErrExtensionNotFound
}

func (m *memExtRepo) ListActive() ([]models.WeeklyLogExtension, error) { return nil, nil }

type memDocRepo struct {
	mu     sync.Mutex
	nextID uint64
	items  map[uint64]*models.InternshipDocument
}

func (m *memDocRepo) Create(doc *models.InternshipDocument) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	doc.ID = m.nextID
	copyD := *doc
	m.items[doc.ID] = &copyD
	return nil
}
func (m *memDocRepo) ListByInternship(internshipID uint64) ([]models.InternshipDocument, error) {
	return nil, nil
}
func (m *memDocRepo) FindByIDAndInternship(id, internshipID uint64) (*models.InternshipDocument, error) {
	return nil, repositories.ErrDocumentNotFound
}

type memStorage struct{}

func (s *memStorage) Upload(ctx context.Context, fileHeader *multipart.FileHeader, subDir string) (*utils.SavedFileInfo, error) {
	return &utils.SavedFileInfo{
		OriginalFilename: fileHeader.Filename,
		StoredFilename:   "stored.pdf",
		StoragePath:      subDir + "/stored.pdf",
		MimeType:         "application/pdf",
		FileSize:         128,
	}, nil
}

func (s *memStorage) Download(ctx context.Context, objectPath string) (io.ReadCloser, string, int64, error) {
	return io.NopCloser(strings.NewReader("%PDF-1.4")), "application/pdf", 8, nil
}

// --- Test Harness ---

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	companyRepo := &memCompanyRepo{items: map[uint64]*models.Company{
		1: {ID: 1, Name: "Acme Cloud", IsActive: true, Status: models.RecordStatusActive},
		2: {ID: 2, Name: "Vertex Labs", IsActive: true, Status: models.RecordStatusActive},
	}}
	internshipRepo := &memInternshipRepo{items: make(map[uint64]*models.Internship)}
	mappingRepo := &memMappingRepo{pairs: map[uint64]uint64{1: 4, 2: 5}}
	logRepo := &memLogRepo{items: make(map[uint64]*models.WeeklyLog)}
	extRepo := &memExtRepo{}
	docRepo := &memDocRepo{items: make(map[uint64]*models.InternshipDocument)}
	storage := &memStorage{}

	internshipSvc := services.NewInternshipService(internshipRepo, companyRepo, mappingRepo)
	lifecycleSvc := services.NewLifecycleService(internshipRepo, logRepo, docRepo, mappingRepo, storage)
	logSvc := services.NewWeeklyLogService(logRepo, internshipRepo, mappingRepo, extRepo)
	mentorSvc := services.NewMentorService(mappingRepo, internshipRepo, logRepo)

	internshipHandler := handlers.NewInternshipHandler(internshipSvc, lifecycleSvc)
	logHandler := handlers.NewWeeklyLogHandler(logSvc)
	mentorHandler := handlers.NewMentorHandler(mentorSvc)

	authMW := middleware.AuthMiddleware(testJWTSecret)
	v1 := r.Group("/api/v1")
	routes.RegisterInternshipRoutes(v1, internshipHandler, authMW)
	routes.RegisterWeeklyLogRoutes(v1, logHandler, authMW)
	routes.RegisterMentorRoutes(v1, mentorHandler, authMW)
	v1.POST("/admin/internships/:id/offer-review", authMW, middleware.RoleMiddleware(models.RoleAdmin), internshipHandler.AdminReviewOffer)
	v1.POST("/admin/log-extensions", authMW, middleware.RoleMiddleware(models.RoleAdmin), logHandler.GrantExtension)

	return r
}

func makeToken(t *testing.T, userID uint64, role string) string {
	t.Helper()
	tok, err := utils.GenerateToken(userID, role, testJWTSecret, time.Hour)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}
	return tok
}

func doJSON(r *gin.Engine, method, path, token string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func doMultipartTransition(r *gin.Engine, path, token, action, date string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("action", action)
	_ = mw.WriteField("date", date)
	fw, _ := mw.CreateFormFile("document", "proof.pdf")
	_, _ = fw.Write([]byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%EOF"))
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// --- Tests ---

func TestAuthenticationAndInputValidation(t *testing.T) {
	r := setupTestRouter()

	// Missing token -> 401
	if w := doJSON(r, http.MethodGet, "/api/v1/internships/mine", "", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got %d", w.Code)
	}

	// Invalid token -> 401
	if w := doJSON(r, http.MethodGet, "/api/v1/internships/mine", "invalid.jwt.token", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", w.Code)
	}

	// Expired token -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/internships/mine", nil)
	expired := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJyb2xlIjoic3R1ZGVudCIsImV4cCI6MTYwMDAwMDAwMH0.invalid"
	req.Header.Set("Authorization", "Bearer "+expired)
	wExp := httptest.NewRecorder()
	r.ServeHTTP(wExp, req)
	if wExp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for expired/bad token, got %d", wExp.Code)
	}

	// Malformed / 0 ID -> 400, nonexistent ID -> 404
	student1 := makeToken(t, 1, models.RoleStudent)
	if w := doJSON(r, http.MethodGet, "/api/v1/internships/0", student1, nil); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for id=0, got %d", w.Code)
	}
	if w := doJSON(r, http.MethodGet, "/api/v1/internships/9999", student1, nil); w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for nonexistent id, got %d", w.Code)
	}
}

func TestOwnershipIDORLifecycleLogsAndAdminSoftDelete(t *testing.T) {
	r := setupTestRouter()
	student1 := makeToken(t, 1, models.RoleStudent)
	student2 := makeToken(t, 2, models.RoleStudent)
	mentor1 := makeToken(t, 4, models.RoleMentor) // assigned to student 1
	mentor2 := makeToken(t, 5, models.RoleMentor) // NOT assigned to student 1
	admin := makeToken(t, 7, models.RoleAdmin)

	today := time.Now().Format("2006-01-02")
	endDate := time.Now().AddDate(0, 0, 6).Format("2006-01-02") // 1-week internship

	// 1. Student 1 creates internship in draft
	w := doJSON(r, http.MethodPost, "/api/v1/internships", student1, map[string]interface{}{
		"company_id": 1,
		"role_title": "Backend Go Intern",
		"start_date": today,
		"end_date":   endDate,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 create, got %d: %s", w.Code, w.Body.String())
	}

	// 2. IDOR: Student 2 cannot read, update, transition, or submit logs for Student 1's internship
	if w := doJSON(r, http.MethodGet, "/api/v1/internships/1", student2, nil); w.Code != http.StatusForbidden {
		t.Fatalf("IDOR read expected 403, got %d", w.Code)
	}
	if w := doJSON(r, http.MethodPut, "/api/v1/internships/1", student2, map[string]interface{}{
		"company_id": 1, "role_title": "Hacked", "start_date": today, "end_date": endDate,
	}); w.Code != http.StatusForbidden {
		t.Fatalf("IDOR update expected 403, got %d", w.Code)
	}
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/1/transition", student2, map[string]string{"action": "apply"}); w.Code != http.StatusForbidden {
		t.Fatalf("IDOR transition expected 403, got %d", w.Code)
	}
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/1/logs", student2, map[string]interface{}{"week_no": 1, "work_summary": "x"}); w.Code != http.StatusForbidden {
		t.Fatalf("IDOR log submit expected 403, got %d", w.Code)
	}

	// 3. Invalid transition (draft -> complete) -> 400
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/1/transition", student1, map[string]string{"action": "complete", "date": today}); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for illegal transition draft->complete, got %d", w.Code)
	}

	// 4. Weekly log blocked before joined -> 400
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/1/logs", student1, map[string]interface{}{"week_no": 1, "work_summary": "Early log"}); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for log before joined, got %d", w.Code)
	}

	// 5. Update allowed in draft (and ignores client lifecycle_status)
	if w := doJSON(r, http.MethodPut, "/api/v1/internships/1", student1, map[string]interface{}{
		"company_id": 1, "role_title": "Go Platform Intern", "start_date": today, "end_date": endDate, "lifecycle_status": "completed",
	}); w.Code != http.StatusOK {
		t.Fatalf("expected 200 update in draft, got %d: %s", w.Code, w.Body.String())
	}

	// 6. Lifecycle: apply -> offer (PDF) -> admin approve offer -> join
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/1/transition", student1, map[string]string{"action": "apply"}); w.Code != http.StatusOK {
		t.Fatalf("apply failed: %d %s", w.Code, w.Body.String())
	}
	if w := doMultipartTransition(r, "/api/v1/internships/1/transition", student1, "offer", today); w.Code != http.StatusOK {
		t.Fatalf("offer failed: %d %s", w.Code, w.Body.String())
	}

	// Update blocked in offered -> 400
	if w := doJSON(r, http.MethodPut, "/api/v1/internships/1", student1, map[string]interface{}{
		"company_id": 1, "role_title": "Blocked", "start_date": today, "end_date": endDate,
	}); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 update in offered, got %d", w.Code)
	}

	// Admin approves offer letter -> 200
	if w := doJSON(r, http.MethodPost, "/api/v1/admin/internships/1/offer-review", admin, map[string]string{"action": "approve"}); w.Code != http.StatusOK {
		t.Fatalf("admin offer approve failed: %d %s", w.Code, w.Body.String())
	}

	// Join -> 200
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/1/transition", student1, map[string]string{"action": "join", "date": today}); w.Code != http.StatusOK {
		t.Fatalf("join failed: %d %s", w.Code, w.Body.String())
	}

	// Grant log extension for week 1 so test passes on any weekday
	extUntil := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
	if w := doJSON(r, http.MethodPost, "/api/v1/admin/log-extensions", admin, map[string]interface{}{
		"internship_id": 1, "week_no": 1, "extended_until": extUntil,
	}); w.Code != http.StatusCreated {
		t.Fatalf("grant extension failed: %d %s", w.Code, w.Body.String())
	}

	// 7. Submit Week 1 log -> 201, duplicate Week 1 -> 409
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/1/logs", student1, map[string]interface{}{"week_no": 1, "work_summary": "Built APIs"}); w.Code != http.StatusCreated {
		t.Fatalf("submit log failed: %d %s", w.Code, w.Body.String())
	}
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/1/logs", student1, map[string]interface{}{"week_no": 1, "work_summary": "Duplicate"}); w.Code != http.StatusConflict {
		t.Fatalf("expected 409 duplicate week_no, got %d", w.Code)
	}

	// 8. Unmapped mentor (mentor2) blocked from reviewing log -> 403
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/logs/1/review", mentor2, map[string]string{"action": "approve"}); w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for unmapped mentor review, got %d", w.Code)
	}

	// 9. Assigned mentor (mentor1) approves log -> 200, double approve -> 409
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/logs/1/review", mentor1, map[string]string{"action": "approve", "remark": "Looks good"}); w.Code != http.StatusOK {
		t.Fatalf("mentor approve failed: %d %s", w.Code, w.Body.String())
	}
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/logs/1/review", mentor1, map[string]string{"action": "approve"}); w.Code != http.StatusConflict {
		t.Fatalf("expected 409 double approve, got %d", w.Code)
	}

	// 10. Unmapped mentor blocked from completing internship -> 403
	if w := doMultipartTransition(r, "/api/v1/internships/1/transition", mentor2, "complete", today); w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for unmapped mentor complete, got %d", w.Code)
	}

	// 11. Assigned mentor completes internship -> 200, and cancel on completed -> 400
	if w := doMultipartTransition(r, "/api/v1/internships/1/transition", mentor1, "complete", today); w.Code != http.StatusOK {
		t.Fatalf("assigned mentor complete failed: %d %s", w.Code, w.Body.String())
	}
	if w := doJSON(r, http.MethodPost, "/api/v1/internships/1/transition", admin, map[string]string{"action": "cancel", "reason": "test"}); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 cancel after completed, got %d", w.Code)
	}

	// 12. Admin filters and soft-delete -> 200, deleted hidden -> 404
	if w := doJSON(r, http.MethodGet, "/api/v1/internships?company_id=1&status=completed", admin, nil); w.Code != http.StatusOK {
		t.Fatalf("admin filter failed: %d", w.Code)
	}
	if w := doJSON(r, http.MethodDelete, "/api/v1/internships/1", admin, nil); w.Code != http.StatusOK {
		t.Fatalf("admin soft-delete failed: %d", w.Code)
	}
	if w := doJSON(r, http.MethodGet, "/api/v1/internships/1", admin, nil); w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for soft-deleted internship, got %d", w.Code)
	}
}
