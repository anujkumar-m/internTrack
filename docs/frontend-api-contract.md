# InternTrack – Frontend API Contract

This document defines the REST API contract between the existing React frontend (`frontend/`) and the Go/Gin backend (`backend/`), derived directly from the frontend pages, forms, components, and master project requirements.

---

## 1. Frontend Inspection Summary

- **Framework**: React 19 + Vite + React Router 7 + TanStack React Query + Axios.
- **API Client (`frontend/lib/api.ts`)**: Uses `axios.create({ baseURL: import.meta.env.VITE_API_BASE_URL || undefined, timeout: 15000 })`. When connected, `VITE_API_BASE_URL` should point to `http://localhost:<APP_PORT>/api/v1` (or `/api/v1` via Vite proxy).
- **Auth Context (`frontend/components/auth-context.tsx`)**:
  - Expects `UserRole = 'student' | 'mentor' | 'admin'`.
  - Expects `AuthenticatedUser = { id: string; role: UserRole; name?: string }`.
  - `AuthAdapter` requires `currentUser()`, `login({ email, password })`, and `logout()`.
- **Error Handling (`frontend/lib/api-errors.ts`)**:
  - Reads `error.response.data.message` (string) and maps HTTP `401`, `403`, `404`, `409`.
- **Mock Data**: No hardcoded mock datasets exist; the frontend currently renders `ConnectionNotice` and `BlankState` placeholders until wired to the backend.

---

## 2. Standard Response & Error Formats

All endpoints (except binary file/CSV downloads) return JSON in the following envelope:

### Success Response
```json
{
  "success": true,
  "message": "Descriptive success message",
  "data": {}
}
```

### Error Response
```json
{
  "success": false,
  "message": "Human-readable error message",
  "error": "ERROR_CODE"
}
```

### Standard HTTP Status Codes & Error Codes
| HTTP Status | `error` Code | Meaning |
|---|---|---|
| `400` | `BAD_REQUEST` / `VALIDATION_ERROR` | Invalid input, invalid ID (`0`/empty/non-numeric), or invalid lifecycle transition |
| `401` | `UNAUTHORIZED` | Missing, expired, or invalid JWT |
| `403` | `FORBIDDEN` | Role mismatch, ownership violation, or mentor mapping violation |
| `404` | `NOT_FOUND` | Record does not exist or is soft-deleted (`status = '0'`) |
| `409` | `CONFLICT` | Duplicate email, duplicate company, duplicate active weekly log, or duplicate mentor mapping |
| `500` | `INTERNAL_ERROR` | Unexpected server error |

---

## 3. Authentication & Base Endpoints

Base prefix: `/api/v1` (Health check at `/health`).

| Method | Endpoint | Auth | Roles | Description |
|---|---|---|---|---|
| `GET` | `/health` | Public | All | Server & DB health check |
| `POST` | `/api/v1/auth/login` | Public | All | Authenticate with email & password, returns JWT + user |
| `POST` | `/api/v1/auth/logout` | JWT | All | Stateless JWT logout acknowledgment (client must remove stored token; token is not server-side revoked) |
| `GET` | `/api/v1/auth/me` | JWT | All | Return current authenticated user (`id`, `name`, `email`, `role`) |

### `POST /api/v1/auth/login`
- **Request**:
```json
{
  "email": "student1@interntrack.edu",
  "password": "Password123!"
}
```
- **Response (`200`)**:
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "<jwt-token>",
    "user": {
      "id": "1",
      "name": "Aarav Sharma",
      "email": "student1@interntrack.edu",
      "role": "student"
    }
  }
}
```

---

## 4. Approved Companies

Used by Students (dropdown in `InternshipForm`) and Admins (`AdminCompanies`, `CompanyForm`, `CompanyDetails`).

| Method | Endpoint | Auth | Roles | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/companies/active` | JWT | `student`, `mentor`, `admin` | List only active, approved companies |
| `GET` | `/api/v1/admin/companies` | JWT | `admin` | List company directory with search, `is_active` filter, and pagination |
| `GET` | `/api/v1/admin/companies/:id` | JWT | `admin` | Get company details |
| `POST` | `/api/v1/admin/companies` | JWT | `admin` | Create approved company |
| `PUT` | `/api/v1/admin/companies/:id` | JWT | `admin` | Update permitted company fields |
| `PATCH` | `/api/v1/admin/companies/:id/status` | JWT | `admin` | Activate or deactivate company (`is_active`) |

### `POST /api/v1/admin/companies` & `PUT /api/v1/admin/companies/:id`
- **Request**:
```json
{
  "name": "Acme Tech Pvt Ltd",
  "website": "https://acmetech.example.com",
  "location": "Bengaluru",
  "description": "Cloud and enterprise software engineering.",
  "contact_details": "hr@acmetech.example.com"
}
```

---

## 5. Student & Internship Endpoints

All student endpoints derive `student_id` exclusively from the authenticated JWT and verify record ownership.

| Method | Endpoint | Auth | Roles | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/student/dashboard` | JWT | `student` | Summary metrics, status counts, upcoming dates, recent feedback |
| `GET` | `/api/v1/internships` | JWT | `admin` | List all active internships with pagination, search, status, company, student, mentor, and date filters |
| `GET` | `/api/v1/internships/mine` | JWT | `student` | List authenticated student's internships (pagination, search, status filter, sorting) |
| `POST` | `/api/v1/internships` | JWT | `student` | Create internship record (starts in `draft`) |
| `GET` | `/api/v1/internships/:id` | JWT | `student`, `mentor`, `admin` | Get internship details (ownership/mapping checked) |
| `PUT` | `/api/v1/internships/:id` | JWT | `student` | Update permitted fields (`company_id`, `role_title`, `start_date`, `end_date`, `description`) in `draft` or `applied` status |
| `POST` | `/api/v1/internships/:id/transition` | JWT | `student` | Transition lifecycle status (`apply`, `offer`, `join`, `complete`, `cancel`) |
| `DELETE` | `/api/v1/internships/:id` | JWT | `student`, `admin` | Soft-delete internship (`status = '0'`; students may delete only `draft`) |

### `POST /api/v1/internships`
- **Request**:
```json
{
  "company_id": 1,
  "role_title": "Software Engineering Intern",
  "start_date": "2026-06-01",
  "end_date": "2026-08-31",
  "description": "Backend API development in Go."
}
```

### `POST /api/v1/internships/:id/transition`
Supports `multipart/form-data` (when attaching a document) or `application/json`:
- `action`: `"apply" | "offer" | "join" | "complete" | "cancel"`
- `date`: optional `YYYY-MM-DD`
- `reason`: required when `action = "cancel"`
- `document`: optional/required file depending on transition

Allowed transitions:
- `draft` → `applied` (`apply`), `cancelled` (`cancel`)
- `applied` → `offered` (`offer`), `cancelled` (`cancel`)
- `offered` → `joined` (`join`), `cancelled` (`cancel`)
- `joined` → `completed` (`complete`), `cancelled` (`cancel`)
- `completed` → terminal (no transitions, cancellation forbidden)
- `cancelled` → terminal

---

## 6. Documents (File Uploads & Downloads)

Supports offer letters (`offer`) and completion certificates (`completion`). Files are stored privately; filesystem paths are never returned in API responses.

| Method | Endpoint | Auth | Roles | Description |
|---|---|---|---|---|
| `POST` | `/api/v1/internships/:id/offer-document` | JWT | `student` | Upload offer letter (`multipart/form-data`: `file` or `document`) |
| `POST` | `/api/v1/internships/:id/completion-document` | JWT | `student` | Upload completion certificate (`multipart/form-data`: `file` or `document`) |
| `GET` | `/api/v1/internships/:id/documents` | JWT | `student`, `mentor`, `admin` | List document metadata for an internship |
| `GET` | `/api/v1/internships/:id/documents/:documentId` | JWT | `student`, `mentor`, `admin` | Download document after ownership/mapping check |

---

## 7. Weekly Logs & Mentor Review

Weekly logs are allowed only when the internship's `lifecycle_status` is `joined` (or `completed` for read/review history).

| Method | Endpoint | Auth | Roles | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/internships/:id/logs` | JWT | `student`, `mentor`, `admin` | List weekly logs for an internship |
| `POST` | `/api/v1/internships/:id/logs` | JWT | `student` | Submit weekly log (`week_no`, `work_summary`, `tasks_completed`, `skills_learned`, `challenges`, `next_week_plan`) |
| `PUT` | `/api/v1/logs/:id` | JWT | `student` | Resubmit a `rejected` weekly log in-place |
| `GET` | `/api/v1/internships/mentor/pending-logs` | JWT | `mentor` | List `submitted` weekly logs from assigned students |
| `POST` | `/api/v1/internships/logs/:logId/review` | JWT | `mentor`, `admin` | Approve or reject a `submitted` weekly log (`action`: `"approve" \| "reject"`, `remark` required on reject) |

### `POST /api/v1/internships/:id/logs`
- **Request**:
```json
{
  "week_no": 1,
  "work_summary": "Set up local dev environment and built initial API handlers.",
  "tasks_completed": "Configured database migrations and health check.",
  "skills_learned": "Go, Gin, GORM, MySQL.",
  "challenges": "Understanding foreign key constraints.",
  "next_week_plan": "Implement JWT authentication middleware."
}
```

### `POST /api/v1/mentor/logs/:id/review`
- **Request**:
```json
{
  "decision": "reject",
  "remark": "Please add more detail on the tasks completed and test results."
}
```

---

## 8. Mentor Workspace

| Method | Endpoint | Auth | Roles | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/mentor/dashboard` | JWT | `mentor` | Metrics (assigned students, active internships, completed, pending reviews) & recent activity |
| `GET` | `/api/v1/mentor/students` | JWT | `mentor` | List students actively assigned to the authenticated mentor |
| `GET` | `/api/v1/mentor/students/:studentId/internships` | JWT | `mentor` | View internships of an assigned student (enforces active mentor mapping) |

---

## 9. Admin Workspace

| Method | Endpoint | Auth | Roles | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/admin/dashboard` | JWT | `admin` | Program-wide metrics, status distribution, recent activity |
| `GET` | `/api/v1/admin/users` | JWT | `admin` | List users (filter by `role`, `is_active`, search) |
| `GET` | `/api/v1/admin/users/:id` | JWT | `admin` | View user details |
| `POST` | `/api/v1/admin/users` | JWT | `admin` | Create user (`name`, `email`, `password`, `role`, `roll_number` / `department`) |
| `PUT` | `/api/v1/admin/users/:id` | JWT | `admin` | Update permitted profile fields (`name`, `roll_number`, `department`) |
| `PATCH` | `/api/v1/admin/users/:id/status` | JWT | `admin` | Activate or deactivate user account |
| `GET` | `/api/v1/admin/mentor-mappings` | JWT | `admin` | List active mentor-to-student mappings |
| `POST` | `/api/v1/admin/mentor-mappings` | JWT | `admin` | Assign mentor to student (`mentor_id`, `student_id`) |
| `PUT` | `/api/v1/admin/mentor-mappings/:id` | JWT | `admin` | Update an active mentor-to-student mapping |
| `DELETE` | `/api/v1/admin/mentor-mappings/:id` | JWT | `admin` | Soft-delete mentor mapping (`status = '0'`) |
| `GET` | `/api/v1/admin/reports` | JWT | `admin` | Aggregated statistics (status breakdown, completion stats, company distribution, student progress) |
| `GET` | `/api/v1/admin/reports/export` | JWT | `admin` | Export authorized internship report as CSV |
