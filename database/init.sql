-- PostgreSQL Database Schema for University Final-Year Project Management System (UFPMS)

-- Drop tables if they exist (for clean initialization)
DROP TABLE IF EXISTS audit_logs CASCADE;
DROP TABLE IF EXISTS evaluations CASCADE;
DROP TABLE IF EXISTS defenses CASCADE;
DROP TABLE IF EXISTS reviews CASCADE;
DROP TABLE IF EXISTS submissions CASCADE;
DROP TABLE IF EXISTS milestones CASCADE;
DROP TABLE IF EXISTS assignments CASCADE;
DROP TABLE IF EXISTS topics CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- 1. Users Table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(50) NOT NULL,
    last_name VARCHAR(50) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('student', 'supervisor', 'reviewer', 'admin')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. Topics Table
CREATE TABLE topics (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'available' CHECK (status IN ('available', 'pending', 'approved')),
    student_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    supervisor_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 3. Assignments Table (linking students to supervisors and reviewers)
CREATE TABLE assignments (
    id SERIAL PRIMARY KEY,
    student_id INTEGER UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    supervisor_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reviewer_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    academic_year VARCHAR(9) NOT NULL -- e.g. "2025-2026"
);

-- 4. Milestones Table (tracking student progress)
CREATE TABLE milestones (
    id SERIAL PRIMARY KEY,
    student_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'active', 'completed')),
    completed_at TIMESTAMP WITH TIME ZONE,
    UNIQUE (student_id, name)
);

-- 5. Submissions Table
CREATE TABLE submissions (
    id SERIAL PRIMARY KEY,
    student_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    file_type VARCHAR(30) NOT NULL CHECK (file_type IN ('proposal', 'progress_report', 'draft', 'final')),
    file_path VARCHAR(255) NOT NULL,
    version INTEGER DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 6. Reviews Table (feedback from supervisor/reviewer on submissions)
CREATE TABLE reviews (
    id SERIAL PRIMARY KEY,
    submission_id INTEGER NOT NULL REFERENCES submissions(id) ON DELETE CASCADE,
    reviewer_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    comments TEXT NOT NULL,
    score INTEGER CHECK (score >= 0 AND score <= 100),
    status VARCHAR(30) NOT NULL CHECK (status IN ('approved', 'revision_requested')),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 7. Defenses Table
CREATE TABLE defenses (
    id SERIAL PRIMARY KEY,
    student_id INTEGER UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    defense_date TIMESTAMP WITH TIME ZONE NOT NULL,
    location VARCHAR(150) NOT NULL, -- room number or video link
    committee_members TEXT NOT NULL -- stored as JSON or comma-separated names
);

-- 8. Evaluations Table (scores given during defense)
CREATE TABLE evaluations (
    id SERIAL PRIMARY KEY,
    defense_id INTEGER NOT NULL REFERENCES defenses(id) ON DELETE CASCADE,
    evaluator_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    score INTEGER NOT NULL CHECK (score >= 0 AND score <= 100),
    comments TEXT,
    UNIQUE (defense_id, evaluator_id)
);

-- 9. Audit Logs Table
CREATE TABLE audit_logs (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    details TEXT,
    ip_address VARCHAR(45),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create Indexes for performance optimization
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_topics_student ON topics(student_id);
CREATE INDEX idx_topics_supervisor ON topics(supervisor_id);
CREATE INDEX idx_assignments_student ON assignments(student_id);
CREATE INDEX idx_milestones_student ON milestones(student_id);
CREATE INDEX idx_submissions_student ON submissions(student_id);
CREATE INDEX idx_reviews_submission ON reviews(submission_id);
CREATE INDEX idx_evaluations_defense ON evaluations(defense_id);
CREATE INDEX idx_audit_logs_user ON audit_logs(user_id);


-- Seed Data (Default passwords for all users is "password123", pre-hashed with bcrypt)
-- Hashes generated via bcrypt-generating tool (cost = 10): $2a$10$Y7z1e.R.4X.7Q7/i7tC4EebN.xPz39tT3N6N.1i8hW32G0Q.7eX8q

INSERT INTO users (email, password_hash, first_name, last_name, role) VALUES
('admin@aitu.edu.kz', '$2a$10$Y7z1e.R.4X.7Q7/i7tC4EebN.xPz39tT3N6N.1i8hW32G0Q.7eX8q', 'Bakgeldi', 'Alkhabay', 'admin'),
('supervisor@aitu.edu.kz', '$2a$10$Y7z1e.R.4X.7Q7/i7tC4EebN.xPz39tT3N6N.1i8hW32G0Q.7eX8q', 'Vasily', 'Abramov', 'supervisor'),
('reviewer@aitu.edu.kz', '$2a$10$Y7z1e.R.4X.7Q7/i7tC4EebN.xPz39tT3N6N.1i8hW32G0Q.7eX8q', 'Dmitry', 'Ivanov', 'reviewer'),
('student@aitu.edu.kz', '$2a$10$Y7z1e.R.4X.7Q7/i7tC4EebN.xPz39tT3N6N.1i8hW32G0Q.7eX8q', 'Ilnur', 'Saipiev', 'student');

-- Pre-seed some available topics
INSERT INTO topics (title, description, status, supervisor_id) VALUES
('AI-assisted Plagiarism Risk Analyzer for Military Theses', 'Development of a similarity-checking tool with semantic matching and document parsers tailored for technical military science research.', 'available', 2),
('Tactical Communication Network Simulator', 'Design and implementation of a discrete-event simulator for military-grade mesh networks, measuring routing latency and packet losses.', 'available', 2),
('Security Audit Framework for Graduation Portals', 'A system implementing real-time penetration testing simulations, log aggregation, and JWT authorization checks.', 'available', 2);
