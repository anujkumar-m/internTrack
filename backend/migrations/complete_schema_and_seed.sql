-- InternTrack: Complete MySQL 8.0 Schema & Development Seed Script
-- Run this script once on a fresh MySQL 8.0 instance.

CREATE DATABASE IF NOT EXISTS interntrack
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_unicode_ci;

USE interntrack;

-- 1. Users
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name VARCHAR(150) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role ENUM('student', 'mentor', 'admin') NOT NULL,
    roll_number VARCHAR(64) NULL,
    department VARCHAR(120) NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    status CHAR(1) NOT NULL DEFAULT '1' COMMENT '1 = active, 0 = soft-deleted',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_users_email (email),
    INDEX idx_users_role_status (role, status),
    INDEX idx_users_is_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 2. Approved Companies
CREATE TABLE IF NOT EXISTS companies (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name VARCHAR(200) NOT NULL,
    website VARCHAR(255) NULL,
    location VARCHAR(200) NULL,
    description TEXT NULL,
    contact_details VARCHAR(255) NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    status CHAR(1) NOT NULL DEFAULT '1' COMMENT '1 = active, 0 = soft-deleted',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_companies_name (name),
    INDEX idx_companies_active_status (is_active, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 3. Internships (lifecycle_status is strictly separate from soft-delete status)
CREATE TABLE IF NOT EXISTS internships (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    student_id BIGINT UNSIGNED NOT NULL,
    company_id BIGINT UNSIGNED NOT NULL,
    role VARCHAR(200) NOT NULL,
    description TEXT NULL,
    start_date DATE NULL,
    end_date DATE NULL,
    lifecycle_status ENUM('draft', 'applied', 'offered', 'joined', 'completed', 'cancelled') NOT NULL DEFAULT 'draft',
    applied_at TIMESTAMP NULL,
    offered_at TIMESTAMP NULL,
    joined_at TIMESTAMP NULL,
    completed_at TIMESTAMP NULL,
    cancelled_at TIMESTAMP NULL,
    cancellation_reason TEXT NULL,
    offer_letter_path VARCHAR(500) NULL,
    completion_doc_path VARCHAR(500) NULL,
    offer_approval_status ENUM('none', 'pending', 'approved', 'rejected') NOT NULL DEFAULT 'none',
    offer_reviewed_by BIGINT UNSIGNED NULL,
    offer_review_remark TEXT NULL,
    offer_reviewed_at TIMESTAMP NULL,
    mentor_user_id BIGINT UNSIGNED NULL,
    status CHAR(1) NOT NULL DEFAULT '1' COMMENT '1 = active, 0 = soft-deleted',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT fk_internships_student FOREIGN KEY (student_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_internships_company FOREIGN KEY (company_id) REFERENCES companies (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    INDEX idx_internships_student_status (student_id, status),
    INDEX idx_internships_company_status (company_id, status),
    INDEX idx_internships_lifecycle_status (lifecycle_status, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. Mentor Mappings (enforces at most one active mentor per student)
CREATE TABLE IF NOT EXISTS mentor_mappings (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    mentor_id BIGINT UNSIGNED NOT NULL,
    student_id BIGINT UNSIGNED NOT NULL,
    assigned_by BIGINT UNSIGNED NOT NULL,
    active_student_id BIGINT UNSIGNED GENERATED ALWAYS AS (IF(status = '1', student_id, NULL)) STORED,
    status CHAR(1) NOT NULL DEFAULT '1' COMMENT '1 = active, 0 = soft-deleted',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT fk_mentor_mappings_mentor FOREIGN KEY (mentor_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_mentor_mappings_student FOREIGN KEY (student_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_mentor_mappings_assigned_by FOREIGN KEY (assigned_by) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    UNIQUE KEY uq_mentor_mappings_active_student (active_student_id),
    INDEX idx_mentor_mappings_mentor_status (mentor_id, status),
    INDEX idx_mentor_mappings_student_status (student_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. Weekly Progress Logs (enforces one active log per internship and week_number)
CREATE TABLE IF NOT EXISTS weekly_logs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    internship_id BIGINT UNSIGNED NOT NULL,
    student_id BIGINT UNSIGNED NOT NULL,
    week_number INT UNSIGNED NOT NULL,
    summary TEXT NOT NULL,
    tasks_completed TEXT NULL,
    skills_learned TEXT NULL,
    challenges TEXT NULL,
    next_week_plan TEXT NULL,
    review_status ENUM('submitted', 'approved', 'rejected') NOT NULL DEFAULT 'submitted',
    reviewed_by BIGINT UNSIGNED NULL,
    review_remark TEXT NULL,
    reviewed_at TIMESTAMP NULL,
    submitted_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    active_week INT UNSIGNED GENERATED ALWAYS AS (IF(status = '1', week_number, NULL)) STORED,
    status CHAR(1) NOT NULL DEFAULT '1' COMMENT '1 = active, 0 = soft-deleted',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT fk_weekly_logs_internship FOREIGN KEY (internship_id) REFERENCES internships (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_weekly_logs_student FOREIGN KEY (student_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_weekly_logs_reviewer FOREIGN KEY (reviewed_by) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    UNIQUE KEY uq_weekly_logs_active_week (internship_id, active_week),
    INDEX idx_weekly_logs_student_status (student_id, status),
    INDEX idx_weekly_logs_review_status (review_status, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 6. Internship Documents
CREATE TABLE IF NOT EXISTS internship_documents (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    internship_id BIGINT UNSIGNED NOT NULL,
    student_id BIGINT UNSIGNED NOT NULL,
    document_type ENUM('offer', 'completion') NOT NULL,
    original_filename VARCHAR(255) NOT NULL,
    stored_filename VARCHAR(255) NOT NULL,
    storage_path VARCHAR(500) NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    file_size BIGINT UNSIGNED NOT NULL,
    uploaded_by BIGINT UNSIGNED NOT NULL,
    status CHAR(1) NOT NULL DEFAULT '1' COMMENT '1 = active, 0 = soft-deleted',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT fk_documents_internship FOREIGN KEY (internship_id) REFERENCES internships (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_documents_student FOREIGN KEY (student_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_documents_uploaded_by FOREIGN KEY (uploaded_by) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    INDEX idx_documents_internship_type_status (internship_id, document_type, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 7. Weekly Log Date Extensions (granted by admins for missed weeks)
CREATE TABLE IF NOT EXISTS weekly_log_extensions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    internship_id BIGINT UNSIGNED NOT NULL,
    student_id BIGINT UNSIGNED NOT NULL,
    week_number INT UNSIGNED NOT NULL,
    extended_until DATE NOT NULL,
    reason TEXT NULL,
    granted_by BIGINT UNSIGNED NOT NULL,
    status CHAR(1) NOT NULL DEFAULT '1' COMMENT '1 = active, 0 = soft-deleted',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT fk_ext_internship FOREIGN KEY (internship_id) REFERENCES internships (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_ext_student FOREIGN KEY (student_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_ext_granted_by FOREIGN KEY (granted_by) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    INDEX idx_ext_internship_week_status (internship_id, week_number, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 8. Temporary Mentor Requests & Direct Allocations
CREATE TABLE IF NOT EXISTS temporary_mentor_requests (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    student_id BIGINT UNSIGNED NOT NULL,
    requesting_mentor_id BIGINT UNSIGNED NULL,
    temporary_mentor_id BIGINT UNSIGNED NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    reason TEXT NOT NULL,
    request_status ENUM('pending', 'approved', 'rejected') NOT NULL DEFAULT 'pending',
    reviewed_by BIGINT UNSIGNED NULL,
    review_remark TEXT NULL,
    reviewed_at TIMESTAMP NULL,
    status CHAR(1) NOT NULL DEFAULT '1' COMMENT '1 = active, 0 = soft-deleted/revoked',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT fk_tmr_student FOREIGN KEY (student_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_tmr_req_mentor FOREIGN KEY (requesting_mentor_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_tmr_temp_mentor FOREIGN KEY (temporary_mentor_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_tmr_reviewer FOREIGN KEY (reviewed_by) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    INDEX idx_tmr_temp_access (temporary_mentor_id, student_id, request_status, status),
    INDEX idx_tmr_req_mentor (requesting_mentor_id, status),
    INDEX idx_tmr_status (request_status, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 7. Development Seed Data (bcrypt hash for 'Password123!')
INSERT INTO users (id, name, email, password_hash, role, roll_number, department, is_active, status) VALUES
    (1, 'Aarav Sharma', 'student1@interntrack.edu', '$2a$10$rLG0/.TeivHBvHtdh.4.XeOgNCJE0uqUtkuNtygCQMxqEhheV92Fa', 'student', 'CS2023001', 'Computer Science', TRUE, '1'),
    (2, 'Priya Nair', 'student2@interntrack.edu', '$2a$10$rLG0/.TeivHBvHtdh.4.XeOgNCJE0uqUtkuNtygCQMxqEhheV92Fa', 'student', 'CS2023002', 'Computer Science', TRUE, '1'),
    (3, 'Rohan Verma', 'student3@interntrack.edu', '$2a$10$rLG0/.TeivHBvHtdh.4.XeOgNCJE0uqUtkuNtygCQMxqEhheV92Fa', 'student', 'EC2023014', 'Electronics', TRUE, '1'),
    (4, 'Dr. Meera Iyer', 'mentor1@interntrack.edu', '$2a$10$rLG0/.TeivHBvHtdh.4.XeOgNCJE0uqUtkuNtygCQMxqEhheV92Fa', 'mentor', NULL, 'Computer Science', TRUE, '1'),
    (5, 'Prof. Vikram Rao', 'mentor2@interntrack.edu', '$2a$10$rLG0/.TeivHBvHtdh.4.XeOgNCJE0uqUtkuNtygCQMxqEhheV92Fa', 'mentor', NULL, 'Computer Science', TRUE, '1'),
    (6, 'Dr. Ananya Sen', 'mentor3@interntrack.edu', '$2a$10$rLG0/.TeivHBvHtdh.4.XeOgNCJE0uqUtkuNtygCQMxqEhheV92Fa', 'mentor', NULL, 'Electronics', TRUE, '1'),
    (7, 'Rajesh Kulkarni', 'admin1@interntrack.edu', '$2a$10$rLG0/.TeivHBvHtdh.4.XeOgNCJE0uqUtkuNtygCQMxqEhheV92Fa', 'admin', NULL, 'Placement Cell', TRUE, '1'),
    (8, 'Kavita Deshmukh', 'admin2@interntrack.edu', '$2a$10$rLG0/.TeivHBvHtdh.4.XeOgNCJE0uqUtkuNtygCQMxqEhheV92Fa', 'admin', NULL, 'Academic Affairs', TRUE, '1'),
    (9, 'Suresh Menon', 'admin3@interntrack.edu', '$2a$10$rLG0/.TeivHBvHtdh.4.XeOgNCJE0uqUtkuNtygCQMxqEhheV92Fa', 'admin', NULL, 'Placement Cell', TRUE, '1')
ON DUPLICATE KEY UPDATE name = VALUES(name);

INSERT INTO companies (id, name, website, location, description, is_active, status) VALUES
    (1, 'Acme Cloud Systems', 'https://acmecloud.example.com', 'Bengaluru', 'Enterprise cloud infrastructure and developer tooling.', TRUE, '1'),
    (2, 'Vertex Data Labs', 'https://vertexdata.example.com', 'Hyderabad', 'Applied data engineering and analytics platforms.', TRUE, '1'),
    (3, 'Kinetix Embedded', 'https://kinetix.example.com', 'Pune', 'IoT firmware and industrial automation solutions.', TRUE, '1'),
    (4, 'Nova FinTech Pvt Ltd', 'https://novafintech.example.com', 'Mumbai', 'Digital payments and core banking software.', TRUE, '1')
ON DUPLICATE KEY UPDATE name = VALUES(name);

INSERT INTO mentor_mappings (id, mentor_id, student_id, assigned_by, status) VALUES
    (1, 4, 1, 7, '1'),
    (2, 5, 2, 7, '1'),
    (3, 6, 3, 8, '1')
ON DUPLICATE KEY UPDATE mentor_id = VALUES(mentor_id);
