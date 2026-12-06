# InternTrack – Campus Internship Monitoring Portal

InternTrack is a full-stack campus internship monitoring and management portal built for **Students**, **Mentors**, and **Administrators** using **Go (Gin + GORM)**, **React (TypeScript + Vite)**, and **MySQL / TiDB Cloud**.

---

## 1. Overview & Problem Statement

Colleges need structured placement-cell and faculty oversight over student internships rather than ad-hoc spreadsheets or free-form notes. InternTrack enforces:
- Selection strictly from **admin-approved companies** (students cannot create arbitrary company records).
- A server-controlled **internship lifecycle** (`draft → applied → offered → joined → completed`, plus `cancelled` from non-completed states).
- **Admin verification of uploaded offer letters** before a student can mark an internship as `joined` or be assigned a mentor.
- **Weekly progress logs** submitted only after joining, with one unique active log per week, mentor review (`approve` / `reject` with remark), and rejected-log resubmission.
- **Strict ownership & IDOR protection** derived from signed JWT claims.

---

## 2. Features by Role

| Role | Capabilities |
|---|---|
| **Student** | Register internships for approved companies, edit in `draft`/`applied`, advance lifecycle (`apply`, `offer` with PDF, `join`, `complete` with PDF, `cancel`), submit & resubmit weekly logs, view/download documents. |
| **Mentor** | View assigned students (including active temporary coverage), inspect student internships & uploaded PDFs, approve/reject pending weekly logs with remarks, mark a mapped student's `joined` internship `completed`, request temporary mentor coverage. |
| **Admin** | Approve/reject student offer letters, manage approved companies & user accounts (passwordless/Google Sign-In or password), assign mentors & temporary mentors, view/filter all internships, grant weekly log date extensions, soft-delete records (`status = '0'`), view analytics & export CSV reports. |

---

## 3. Technology Stack & Architecture

- **Backend**: Go (`1.22+`), Gin, GORM, `golang-jwt/jwt/v5`, `bcrypt`, `godotenv`
- **Database**: MySQL 8.0 / TiDB Cloud Serverless (`database/schema.sql`, `database/seed.sql`, `backend/migrations/complete_schema_and_seed.sql`)
- **Storage**: Supabase Private Storage (`utils/file.go`) for PDF offer letters and completion certificates
- **Frontend**: React 19, TypeScript, Vite, React Router 7, TanStack React Query, Axios, Google Identity Services
- **Architecture**: Clean layered Go backend (`routes → middleware → handlers → services → repositories → models`) paired with a role-guarded React SPA.

---

## 4. Folder Structure

```text
├── backend/
│   ├── cmd/api/main.go             # Application entrypoint
│   ├── config/                     # Env config & MySQL/TiDB connection
│   ├── internal/
│   │   ├── handlers/               # Gin HTTP handlers & DTO binding
│   │   ├── middleware/             # JWT auth, role guard, CORS & security headers
│   │   ├── models/                 # GORM models (soft-delete status = '1'/'0')
│   │   ├── repositories/           # Parameterized SQL/GORM queries
│   │   ├── routes/                 # /api/v1 route registration
│   │   ├── services/               # Ownership checks & lifecycle business rules
│   │   └── utils/                  # JWT, bcrypt, ID parsing, Supabase PDF storage
│   ├── migrations/complete_schema_and_seed.sql
├── database/
│   ├── schema.sql                  # Clean DDL schema
│   └── seed.sql                    # Seed users (3/role), companies, mappings, sample logs
├── docs/
│   └── api-demos.md                # curl/HTTP demos for happy path, 403 IDOR, 400/409 errors
├── frontend/
│   ├── app/                        # Router entrypoint & global CSS
│   ├── components/                 # Login, dashboards, forms, explorer, guards
│   ├── lib/                        # Axios client & API types
│   └── vercel.json                 # Vercel SPA rewrite configuration
└── render.yaml                     # Render Go Web Service blueprint
```

---

## 5. Prerequisites

- Go `1.22+`
- MySQL `8.0+` or TiDB Cloud Serverless cluster
- Node.js `20+` and `npm` / `pnpm`
- Supabase project (for private PDF bucket) and optional Google OAuth 2.0 Client ID

---

## 6. Database Setup (Schema & Seed)

Run `database/schema.sql` followed by `database/seed.sql` (or run `backend/migrations/complete_schema_and_seed.sql` in one step):

```powershell
mysql -h <DB_HOST> -P <DB_PORT> -u <DB_USER> -p < "g:\IECC Project\database\schema.sql"
mysql -h <DB_HOST> -P <DB_PORT> -u <DB_USER> -p < "g:\IECC Project\database\seed.sql"
```

---

## 7. Environment Variables

### Backend (`backend/.env` — copy from `backend/.env.local.example` or `backend/.env.production.example`)
- `APP_PORT` (or `PORT` on Render, default `8080`), `APP_ENV` (`development` / `production`)
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_TLS` (`true` for TiDB Cloud)
- `JWT_SECRET`, `JWT_EXPIRY` (default `1h`)
- `GOOGLE_CLIENT_ID` (optional, enables Google Sign-In via `GET /api/v1/auth/config` & `POST /api/v1/auth/google`)
- `MAX_UPLOAD_SIZE` (default `5242880`), `SUPABASE_URL`, `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_STORAGE_BUCKET`
- `CORS_ORIGIN` (comma-separated origins, e.g. `http://localhost:3000` or `https://your-app.vercel.app,https://*.vercel.app`)

### Frontend (`frontend/.env.local` / `frontend/.env.production`)
- `VITE_API_BASE_URL` (e.g. `http://localhost:8080/api/v1` locally, `https://<render-app>.onrender.com/api/v1` in production)

---

## 8. Running Locally

### Backend
```powershell
cd "g:\IECC Project\backend"
go run ./cmd/api
```
Verify health at `http://localhost:8080/health`.

### Frontend
```powershell
cd "g:\IECC Project\frontend"
npm install
npm run dev
```
Open `http://localhost:3000`.

---

## 9. Lifecycles & Security Implementation

- **Authentication**: Password login (`POST /api/v1/auth/login`) and Google Sign-In (`POST /api/v1/auth/google`) issue HS256 JWTs (`user_id`, `role`, `exp`, default `1h`). All protected routes validate signature and expiry in `AuthMiddleware`, and the frontend automatically logs out and redirects to `/login` on `401`, JWT expiration, or 1 hour of inactivity.
- **Ownership & IDOR Protection**: `user_id`, `student_id`, and `reviewed_by` are never accepted from request bodies; services verify `internship.StudentID == callerID` or `IsMentorAssignedToStudent(callerID, studentID)`.
- **Internship Lifecycle**: `draft → applied → offered → joined → completed`, plus `* → cancelled` (blocked from `completed`). `PUT /internships/:id` only edits content in `draft`/`applied` and never accepts `lifecycle_status`.
- **Weekly Logs**: Allowed only in `joined` status; `(internship_id, active_week)` uniqueness prevents duplicates (`409`); conditional `ReviewLog` update prevents double-approve/double-reject (`409`); rejected logs can be resubmitted via `PUT /api/v1/logs/:id`.
- **Soft Delete**: `DELETE /api/v1/internships/:id` sets `status = '0'` (student on own `draft`, admin on any). All normal queries filter `status = '1'`.

---

## 10. API Endpoint Summary (`/api/v1`)

| Method | Endpoint | Access |
|---|---|---|
| `POST` | `/auth/login`, `/auth/google` | Public |
| `GET` | `/auth/config`, `/auth/me` | Public / Authenticated |
| `POST` | `/internships` | Student |
| `GET` | `/internships/mine` | Student |
| `GET` | `/internships` | Admin |
| `GET` | `/internships/:id` | Owner, Assigned Mentor, Admin |
| `PUT` | `/internships/:id` | Owner (`draft`/`applied` only) |
| `POST` | `/internships/:id/transition` | Owner, Assigned Mentor (`complete`), Admin |
| `DELETE` | `/internships/:id` | Owner (`draft`), Admin |
| `POST` | `/internships/:id/logs` | Owner (`joined` only) |
| `GET` | `/internships/:id/logs` | Owner, Assigned Mentor, Admin |
| `PUT` | `/logs/:id` | Owner (`rejected` log resubmission) |
| `GET` | `/internships/mentor/pending-logs` | Mentor |
| `POST` | `/internships/logs/:logId/review` | Assigned Mentor, Admin |
| `POST` / `GET` | `/internships/:id/offer-document`, `/completion-document`, `/documents` | Owner / Authorized |

See [docs/api-demos.md](docs/api-demos.md) for full `curl` / HTTP request and response demonstrations.

---

## 11. Testing Instructions

```powershell
# Backend formatting, static analysis, and automated security/workflow tests
cd "g:\IECC Project\backend"
gofmt -w .
go vet ./...
go test -v ./...

# Frontend type-check, production build, and ESLint
cd "g:\IECC Project\frontend"
npm run build
npm run lint
```

---

## 12. Demo Accounts (Seeded Password: `Password123!`)

| Role | Email | Notes |
|---|---|---|
| **Student** | `student1@interntrack.edu`, `student2@interntrack.edu`, `student3@interntrack.edu` | Mapped to Mentors 1, 2, 3 respectively |
| **Mentor** | `mentor1@interntrack.edu`, `mentor2@interntrack.edu`, `mentor3@interntrack.edu` | Mentor 1 owns Student 1 |
| **Admin** | `admin1@interntrack.edu`, `admin2@interntrack.edu`, `admin3@interntrack.edu` | Full admin access |

---

## 13. Known Limitations / Domain Decisions

- **Offer Approval Before Joining**: Unlike a free skip flag, this portal enforces admin approval of an uploaded PDF offer letter before `join` is unlocked.
- **Submission Window**: Weekly logs enforce Friday–Sunday submission windows unless an admin grants a `weekly_log_extensions` deadline override.
- **Temporary Mentor Requests**: Mentors can request temporary coverage for a date range, which admins approve/allocate or revoke.
