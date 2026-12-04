# InternTrack – Security Architecture & Audit

## 1. Authentication & Passwords
- **JWT**: Signed with HS256 (`JWT_SECRET`), containing `user_id` and `role`, with configurable expiration (`JWT_EXPIRY`).
- **Passwords**: Hashed with `bcrypt` (`bcrypt.DefaultCost`). `password_hash` is tagged `json:"-"` and never returned by any endpoint.
- **Account State**: Login and `/auth/me` reject both `is_active = false` and soft-deleted (`status = '0'`) accounts with generic error messages.

## 2. Authorization & Anti-IDOR Controls
- **Role Middleware**: Enforces route-level role access (`student`, `mentor`, `admin`), returning `401` if unauthenticated and `403` on role mismatch.
- **Identity Derivation**: `student_id`, `assigned_by`, and `reviewed_by` are always derived from the authenticated JWT context—client-supplied identity fields are ignored or excluded by explicit DTOs.
- **Ownership & Mapping Checks**:
  - Students can read/update/delete/transition/upload/log **only** their own internships (`403` otherwise).
  - Mentors can view internships, documents, and logs **only** for students with an active `mentor_mappings` record (`403` otherwise).
  - Soft-deleted records (`status = '0'`) are excluded from queries and return `404`.

## 3. Lifecycle & Concurrency Integrity
- `lifecycle_status` cannot be edited via `PUT /api/v1/internships/:id`.
- Transitions execute inside `db.Transaction` with `SELECT ... FOR UPDATE` row locking and conditional `WHERE id = ? AND lifecycle_status = ? AND status = '1'` updates (`409 CONFLICT` on race/stale data).

## 4. File Upload Security
- Allowed types: `.pdf`, `.png`, `.jpg`, `.jpeg` validated by both extension and `http.DetectContentType` magic-byte sniffing.
- Size enforced against `MAX_UPLOAD_SIZE` both before and during stream copy (`io.LimitReader`).
- Files stored outside public web roots under `UPLOAD_DIR/offers/` and `UPLOAD_DIR/completion/` with cryptographically random hex filenames.
- Downloads verify ownership/mentor-mapping, guard against path traversal, and send `X-Content-Type-Options: nosniff`.

## 5. HTTP & Transport Hardening
- Security headers (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`) and strict `CORS_ORIGIN` allowlisting.
- All GORM queries are parameterized; sort columns are strictly whitelisted.
