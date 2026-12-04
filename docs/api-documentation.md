# InternTrack – Complete REST API Documentation

Base URL: `http://localhost:8080` (API prefix: `/api/v1`).  
All JSON responses follow `{ "success": boolean, "message": string, "data"?: any, "error"?: string }`.

## Health & Auth
- `GET /health` — Server & MySQL connectivity check (`200` / `503`)
- `POST /api/v1/auth/login` — Email/password login -> JWT + `user`
- `GET /api/v1/auth/me` — Current authenticated user (JWT)
- `POST /api/v1/auth/logout` — Stateless JWT logout acknowledgment (JWT)

## Companies
- `GET /api/v1/companies/active` — Active approved companies (`student`, `mentor`, `admin`)
- `GET /api/v1/admin/companies` — Paginated company directory (`admin`)
- `GET /api/v1/admin/companies/:id` — Company details (`admin`)
- `POST /api/v1/admin/companies` — Create company (`admin`, `409` on duplicate)
- `PUT /api/v1/admin/companies/:id` — Update company (`admin`)
- `PATCH /api/v1/admin/companies/:id/status` — Activate/deactivate company (`admin`)

## Internships & Lifecycle
- `GET /api/v1/internships` — All active internships with filters (`admin`)
- `POST /api/v1/internships` — Create internship in `draft` (`student`)
- `GET /api/v1/internships/mine` — Authenticated student's internships (`student`)
- `GET /api/v1/internships/:id` — Internship details (`student` owner, assigned `mentor`, `admin`)
- `PUT /api/v1/internships/:id` — Update permitted fields in `draft`/`applied` (`student` owner)
- `POST /api/v1/internships/:id/transition` — Atomic lifecycle transition (`student` owner, `admin`)
- `DELETE /api/v1/internships/:id` — Soft-delete (`status = '0'`) (`student` owner on `draft`, `admin`)

## Documents
- `POST /api/v1/internships/:id/offer-document` — Upload offer letter (`student` owner)
- `POST /api/v1/internships/:id/completion-document` — Upload completion certificate (`student` owner)
- `GET /api/v1/internships/:id/documents` — List document metadata (`student` owner, assigned `mentor`, `admin`)
- `GET /api/v1/internships/:id/documents/:documentId` — Authorized file download (`student` owner, assigned `mentor`, `admin`)

## Weekly Logs & Mentor Reviews
- `POST /api/v1/internships/:id/logs` — Submit weekly log in `joined` status (`student` owner)
- `GET /api/v1/internships/:id/logs` — List weekly logs (`student` owner, assigned `mentor`, `admin`)
- `PUT /api/v1/logs/:id` — Resubmit `rejected` log in-place (`student` owner)
- `GET /api/v1/internships/mentor/pending-logs` — Submitted logs from assigned students (`mentor`)
- `POST /api/v1/internships/logs/:logId/review` — Approve/reject submitted log (`mentor` assigned, `admin`)

## Mentor Workspace & Admin Management
- `GET /api/v1/mentor/students` — Assigned students (`mentor`)
- `GET /api/v1/mentor/students/:studentId/internships` — Assigned student's internships (`mentor`)
- `GET /api/v1/admin/mentor-mappings` / `POST` / `PUT /:id` / `DELETE /:id` (`admin`)
- `GET /api/v1/admin/users` / `GET /:id` / `POST` / `PUT /:id` / `PATCH /:id/status` (`admin`)
- `GET /api/v1/admin/dashboard`, `GET /api/v1/student/dashboard`, `GET /api/v1/mentor/dashboard`
- `GET /api/v1/admin/reports`, `GET /api/v1/admin/reports/export` (`admin`)
