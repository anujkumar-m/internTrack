-- InternTrack: Development Seed Data
-- Run after database/schema.sql. All seeded demo accounts use password: Password123!

USE interntrack;

-- 1. Seed Users (3 students, 3 mentors, 3 admins; bcrypt hash for 'Password123!')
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

-- 2. Approved Companies
INSERT INTO companies (id, name, website, location, description, is_active, status) VALUES
    (1, 'Acme Cloud Systems', 'https://acmecloud.example.com', 'Bengaluru', 'Enterprise cloud infrastructure and developer tooling.', TRUE, '1'),
    (2, 'Vertex Data Labs', 'https://vertexdata.example.com', 'Hyderabad', 'Applied data engineering and analytics platforms.', TRUE, '1'),
    (3, 'Kinetix Embedded', 'https://kinetix.example.com', 'Pune', 'IoT firmware and industrial automation solutions.', TRUE, '1'),
    (4, 'Nova FinTech Pvt Ltd', 'https://novafintech.example.com', 'Mumbai', 'Digital payments and core banking software.', TRUE, '1')
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 3. Mentor-Student Mappings
INSERT INTO mentor_mappings (id, mentor_id, student_id, assigned_by, status) VALUES
    (1, 4, 1, 7, '1'),
    (2, 5, 2, 7, '1'),
    (3, 6, 3, 8, '1')
ON DUPLICATE KEY UPDATE mentor_id = VALUES(mentor_id);

-- 4. Example Internship Records
INSERT INTO internships (id, student_id, company_id, role, description, start_date, end_date, lifecycle_status, offer_approval_status, status) VALUES
    (1, 1, 1, 'Backend Go Intern', 'Working on microservices and REST APIs in Go.', '2026-06-01', '2026-07-12', 'joined', 'approved', '1'),
    (2, 2, 2, 'Data Engineering Intern', 'Building ETL pipelines and SQL transformations.', '2026-06-15', '2026-08-15', 'applied', 'none', '1'),
    (3, 3, 3, 'Embedded Systems Intern', 'Firmware testing and sensor integration.', '2026-05-01', '2026-06-01', 'draft', 'none', '1')
ON DUPLICATE KEY UPDATE role = VALUES(role);

-- 5. Example Weekly Logs (for joined internship #1)
INSERT INTO weekly_logs (id, internship_id, student_id, week_number, summary, tasks_completed, skills_learned, review_status, reviewed_by, review_remark, status) VALUES
    (1, 1, 1, 1, 'Completed onboarding and environment setup.', 'Configured Go, TiDB Cloud, and repository.', 'Go Gin, GORM', 'approved', 4, 'Good start!', '1'),
    (2, 1, 1, 2, 'Implemented internship CRUD endpoints.', 'Added validation and unit tests.', 'REST API design', 'submitted', NULL, NULL, '1')
ON DUPLICATE KEY UPDATE summary = VALUES(summary);
