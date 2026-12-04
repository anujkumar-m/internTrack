# InternTrack – Internship Monitoring & Management System

InternTrack is a college internship monitoring and management platform for **Students**, **Mentors**, and **Administrators**. Students register internships they have obtained independently from an approved company directory, track their internship lifecycle, upload offer/completion documents, and submit weekly progress logs reviewed by their assigned mentors.

---

## 1. Technology Stack

- **Backend**: Go (`1.22+`), Gin, GORM, MySQL (`8.0`), JWT (`golang-jwt/jwt/v5`), `bcrypt`, `godotenv`, `go-playground/validator`
- **Frontend**: React 19, TypeScript, Vite, React Router 7, TanStack React Query, Axios
- **Database**: MySQL 8.0 with SQL migrations (`backend/migrations/`)

---

## 2. Prerequisites

- Go 1.22+ (`C:\Program Files\Go\bin\go.exe`)
- MySQL Server 8.0
- Node.js 20+ & npm / pnpm (for the frontend)

---

## 3. Database Creation

```sql
CREATE DATABASE IF NOT EXISTS interntrack CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

---

## 4. Environment Configuration

### Backend (`backend/.env`)
Copy `backend/.env.example` to `backend/.env` and set your MySQL credentials and a strong `JWT_SECRET`:
```env
APP_PORT=8080
APP_ENV=development
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_mysql_password
DB_NAME=interntrack
JWT_SECRET=replace_with_a_long_random_secret_key
JWT_EXPIRY=24h
UPLOAD_DIR=./uploads
MAX_UPLOAD_SIZE=5242880
CORS_ORIGIN=http://localhost:3000
```

### Frontend (`frontend/.env`)
Copy `frontend/.env.example` to `frontend/.env` (optional; defaults to `http://localhost:8080/api/v1`):
```env
VITE_API_BASE_URL=http://localhost:8080/api/v1
```

---

## 5. Migration & Seed Instructions

Run all SQL files in `backend/migrations/` in numerical order (`001` through `009`) against `interntrack`:

```powershell
cd "g:\IECC Project\backend\migrations"
Get-ChildItem *.sql | Sort-Object Name | ForEach-Object {
    Get-Content $_.FullName -Raw | & "C:\Program Files\MySQL\MySQL Server 8.0\bin\mysql.exe" -u root -p interntrack
}
```

- `001`–`005`, `007`–`009`: Create/update `users`, `companies`, `internships`, `mentor_mappings`, `weekly_logs`, and `internship_documents`.
- `006_seed_data.sql`: Seeds 3 students, 3 mentors, 3 admins (with bcrypt-hashed passwords), 4 approved companies, and 3 mentor-to-student mappings.

---

## 6. Running the Application

### Backend Startup
```powershell
cd "g:\IECC Project\backend"
& "C:\Program Files\Go\bin\go.exe" run ./cmd/api
```
Server listens on `http://localhost:8080`. Verify with `GET http://localhost:8080/health`.

### Frontend Startup
```powershell
cd "g:\IECC Project\frontend"
npm run dev
```
Frontend runs on `http://localhost:3000`.

---

## 7. Test Commands

### Backend
```powershell
cd "g:\IECC Project\backend"
& "C:\Program Files\Go\bin\gofmt.exe" -w .
& "C:\Program Files\Go\bin\go.exe" vet ./...
& "C:\Program Files\Go\bin\go.exe" test -v ./...
```

### Frontend
```powershell
cd "g:\IECC Project\frontend"
npm run build
npm run lint
```

---

## 8. Development Login Credentials

See [docs/dev-credentials.md](docs/dev-credentials.md) for local development accounts (all seeded accounts use password `Password123!`).

---

## 9. Documentation Index

- [Frontend API Contract](docs/frontend-api-contract.md)
- [API Documentation](docs/api-documentation.md)
- [Database Schema](docs/database-schema.md)
- [Internship Lifecycle Rules](docs/internship-lifecycle.md)
- [Mentor Authorization Rules](docs/mentor-authorization.md)
- [Security Architecture](docs/security.md)
- [API Demonstration Evidence](docs/api-demos.md)
