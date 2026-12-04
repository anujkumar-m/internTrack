-- Development seed data for InternTrack
-- Plaintext passwords are NEVER stored; all users use bcrypt hash for the dev password in docs/dev-credentials.md.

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
