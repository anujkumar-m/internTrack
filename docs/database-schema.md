# InternTrack – Database Schema

MySQL 8.0 (`utf8mb4_unicode_ci`) managed via versioned SQL migrations in `backend/migrations/`.

## Tables

### 1. `users`
- `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`)
- `name`, `email` (`UNIQUE`), `password_hash` (bcrypt, never serialized)
- `role` (`ENUM('student','mentor','admin')`)
- `roll_number`, `department`
- `is_active` (`BOOLEAN DEFAULT TRUE`), `status` (`CHAR(1) DEFAULT '1'`, `'0'` = soft-deleted)
- `created_at`, `updated_at`
- Indexes: `uq_users_email`, `idx_users_role_status`, `idx_users_is_active`

### 2. `companies`
- `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`)
- `name` (`UNIQUE`), `website`, `location`, `description`, `contact_details`
- `is_active` (`BOOLEAN DEFAULT TRUE`), `status` (`CHAR(1) DEFAULT '1'`)
- `created_at`, `updated_at`
- Indexes: `uq_companies_name`, `idx_companies_active_status`

### 3. `internships`
- `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`)
- `student_id` (`FK -> users.id`), `company_id` (`FK -> companies.id`)
- `role`, `description`, `start_date`, `end_date`
- `lifecycle_status` (`ENUM('draft','applied','offered','joined','completed','cancelled') DEFAULT 'draft'`)
- `applied_at`, `offered_at`, `joined_at`, `completed_at`, `cancelled_at`, `cancellation_reason`
- `offer_letter_path`, `completion_doc_path` (private storage paths, never exposed in JSON)
- `status` (`CHAR(1) DEFAULT '1'`, strictly separated from `lifecycle_status`)
- `created_at`, `updated_at`

### 4. `mentor_mappings`
- `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`)
- `mentor_id` (`FK -> users.id`), `student_id` (`FK -> users.id`), `assigned_by` (`FK -> users.id`)
- `active_student_id` (generated column `IF(status = '1', student_id, NULL)` with `UNIQUE KEY uq_mentor_mappings_active_student`)
- `status` (`CHAR(1) DEFAULT '1'`)
- `created_at`, `updated_at`

### 5. `weekly_logs`
- `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`)
- `internship_id` (`FK -> internships.id`), `student_id` (`FK -> users.id`)
- `week_number` (`INT UNSIGNED`), `summary`, `tasks_completed`, `skills_learned`, `challenges`, `next_week_plan`
- `review_status` (`ENUM('submitted','approved','rejected') DEFAULT 'submitted'`)
- `reviewed_by` (`FK -> users.id`), `review_remark`, `reviewed_at`, `submitted_at`
- `active_week` (generated column `IF(status = '1', week_number, NULL)` with `UNIQUE KEY uq_weekly_logs_active_week (internship_id, active_week)`)
- `status` (`CHAR(1) DEFAULT '1'`)

### 6. `internship_documents`
- `id` (`BIGINT UNSIGNED PK AUTO_INCREMENT`)
- `internship_id` (`FK -> internships.id`), `student_id` (`FK -> users.id`), `uploaded_by` (`FK -> users.id`)
- `document_type` (`ENUM('offer','completion')`)
- `original_filename`, `stored_filename` (hidden), `storage_path` (hidden), `mime_type`, `file_size`
- `status` (`CHAR(1) DEFAULT '1'`)
