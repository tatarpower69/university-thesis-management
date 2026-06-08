# Software Requirements Specification (SRS)

## 1. Introduction

### 1.1 Purpose
This document specifies the software requirements for the **University Final-Year Project Management System (UFPMS)**. It is designed to automate and streamline the lifecycle of thesis projects, graduation works, and diplomas, catering to students, academic supervisors, reviewers, and administrators of Astana IT University (specifically adapted for the Military Department context).

### 1.2 Scope
UFPMS is a web-based, full-stack application. It spans:
- User registration, login, profile management, and role-based access control.
- Thesis topic drafting, custom student submissions, and approvals.
- Administration panel to pair students with supervisors and reviewers.
- Interactive milestone dashboards detailing student progress.
- Multi-version document uploads (proposals, drafts, reports).
- Structured reviews, scoring, and text feedback.
- Defense scheduling (dates, panels, room assignments).
- Final grading calculator and comprehensive administrative reports.

---

## 2. Overall Description

### 2.1 Product Perspective
The UFPMS replaces disjointed communications (email, messaging apps, paper forms) with a centralized portal. The system coordinates the academic flow among four major actors and persists all logs and versions to support audit trails required for state academic standards.

### 2.2 User Roles & Roles Matrix
- **Student**: Proposes/selects topics, uploads files, tracks milestones, views reviews.
- **Supervisor**: Creates topics, approves student claims, monitors progress, reviews submissions.
- **Reviewer**: Evaluates final thesis submissions, reviews drafts, submits scores.
- **Administrator**: Oversees all operations, manages users/years, schedules defenses, exports analytics.

| Feature / Role | Student | Supervisor | Reviewer | Administrator |
|----------------|:---:|:---:|:---:|:---:|
| Browse Topics | Yes | Yes | Yes | Yes |
| Propose/Claim Topic | Yes | No | No | No |
| Create/Approve Topic | No | Yes | No | Yes |
| Assign Supervisors | No | No | No | Yes |
| Upload Submission | Yes | No | No | No |
| Grade/Review Submission | No | Yes | Yes | No |
| Schedule Defenses | No | No | No | Yes |
| Log Evaluation Scores | No | No | Yes | Yes |
| Generate Analytical Reports | No | No | No | Yes |

### 2.3 Operating Environment
- **Client**: Modern web browsers (Chrome, Edge, Firefox, Safari). Responsive mobile & desktop.
- **Server**: Run via Docker containerization (Go REST API + PostgreSQL 16 DB + Vue.js Static Assets).

---

## 3. Specific Requirements

### 3.1 Functional Requirements

#### Module 1: User Management
- **Registration**: Users register with AITU email and specify default details.
- **Authentication**: JWT-based login with token expiration. Password encryption using `bcrypt`.
- **Role Control**: Middleware verification on REST endpoints preventing unauthorized actions.

#### Module 2: Thesis Topic Management
- Supervisors create proposed topics.
- Students browse available topics, filter by supervisor, and submit "claim requests".
- Students can write custom topics and submit them to a supervisor for approval.

#### Module 3: Supervisor & Reviewer Assignment
- Administrators assign supervisors to students.
- Administrators assign reviewers to evaluate completed works.
- Visual statistics show supervisor workload (count of active students supervised).

#### Module 4: Milestone Tracking
- Visual progress bar charting stages:
  1. Topic Approval
  2. Literature Review
  3. Proposal Submission
  4. Midterm Progress Review
  5. Draft Submission
  6. Final Submission
  7. Defense Preparation
- Milestones auto-advance or are manually signed off by supervisors when submissions are approved.

#### Module 5: Document Submission & History
- Multi-version tracking. Every uploaded file is tagged with timestamp, file type, and version number.
- Files saved in a secured data directory with paths mapped in PostgreSQL.

#### Module 6: Feedback & Review
- Supervisors leave inline comments on submissions, upload review documents, and request revisions.
- Reviewers write comments and submit grades on final drafts.

#### Module 7: Defense Scheduling
- Admin schedules defense sessions, assigning a date, time slot, virtual/physical room, and committee panel.
- System alerts students of scheduling details.

#### Module 8: Evaluation Module
- Committee panel submits scores (0-100) based on criteria.
- System computes the average committee score, applies formula, and outputs "Pass" or "Fail".

#### Module 9: Reporting & Analytics
- Administrative dashboard with exports showing completion rate, grading distributions, and faculty workload.

---

## 4. Non-Functional Requirements

### 4.1 Security
- Password hashing using `bcrypt`.
- All requests except `/api/auth/login` and `/api/auth/register` require a valid JWT in the HTTP Authorization header.
- CORS configurations to restrict cross-origin access.

### 4.2 Reliability & Fault Tolerance
- Automatic database migrations and database connection retries in the Go backend container.
- Persistent Docker volume storage for both PostgreSQL data and uploaded PDFs.

### 4.3 Usability & Design
- Beautiful custom CSS theme featuring deep indigo/violet base colors, glassmorphic card overlays, high-contrast typography, and smooth CSS transitions.
- Fully responsive on mobile, tablet, and desktop screens.
