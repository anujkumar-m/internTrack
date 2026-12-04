# InternTrack – Mentor Authorization Rules

## 1. Principle of Least Privilege
Holding the `mentor` role grants permission to access mentor endpoints, **never** unrestricted access to all students, internships, documents, or weekly logs. Every mentor read and write operation verifies an active assignment in `mentor_mappings` (`mentor_id = auth_user_id AND student_id = target_student_id AND status = '1'`).

## 2. Mentor Assignment Rules (Admin Only)
- Managed exclusively by `admin` via `/api/v1/admin/mentor-mappings`.
- Both `mentor_id` and `student_id` must reference active (`is_active = true`, `status = '1'`) users with matching roles (`mentor` and `student`).
- Each student can have at most one active mentor mapping (`uq_mentor_mappings_active_student`), returning `409 CONFLICT` on duplicates.
- Deactivation (`DELETE`) sets `status = '0'` (soft-delete).

## 3. Mentor Monitoring Rules
- `GET /api/v1/mentor/students`: Queries only students joined through active `mentor_mappings` for the authenticated mentor.
- `GET /api/v1/mentor/students/:studentId/internships`: Verifies `IsMentorAssignedToStudent(mentorID, studentID)` before returning records; unrelated students return `403 FORBIDDEN`.
- `GET /api/v1/internships/:id`, `GET /api/v1/internships/:id/logs`, and `GET /api/v1/internships/:id/documents/:documentId`: Verify active mentor mapping when the caller is a `mentor`; unrelated records return `403 FORBIDDEN`.
- `GET /api/v1/internships/mentor/pending-logs`: Returns only `review_status = 'submitted'` and `status = '1'` logs belonging to actively assigned students.

## 4. Weekly Log Review Rules
- Endpoint: `POST /api/v1/internships/logs/:logId/review`
- Permitted roles: `mentor` (must be actively assigned to the log's `student_id`) or `admin`. Students receive `403 FORBIDDEN`.
- Reviewer identity (`reviewed_by`) is always derived from the JWT; client-supplied `reviewed_by` is ignored.
- Only `submitted` logs can be reviewed. Repeated review attempts on `approved` or `rejected` logs return `409 CONFLICT` (students must resubmit a rejected log via `PUT /api/v1/logs/:id` before another review can occur).
- Rejecting a log (`action: "reject"`) requires a non-empty `remark` (`400 BAD_REQUEST` if empty).
