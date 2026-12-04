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
    CONSTRAINT fk_mentor_mappings_mentor FOREIGN KEY (mentor_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_mentor_mappings_student FOREIGN KEY (student_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    CONSTRAINT fk_mentor_mappings_assigned_by FOREIGN KEY (assigned_by) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    UNIQUE KEY uq_mentor_mappings_active_student (active_student_id),
    INDEX idx_mentor_mappings_mentor_status (mentor_id, status),
    INDEX idx_mentor_mappings_student_status (student_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
