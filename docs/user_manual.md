# User Manual and Deployment Guide

Welcome to the **University Final-Year Project Management System (UFPMS)**. This guide outlines how to deploy the application via Docker and details instructions for students, academic supervisors, reviewers, and system administrators.

---

## 1. Deployment Guide

### 1.1 Prerequisites
You must have the following tools installed on your host system:
- **Docker** (version 20.10 or higher)
- **Docker Compose** (version 2.0 or higher)

### 1.2 Running the Application
To build and launch the database, Go backend API, and Vue.js frontend SPA in containerized modes:

1. Open a terminal (PowerShell or Bash) and navigate to the project directory:
   ```bash
   cd C:\Users\ilnur\.gemini\antigravity\scratch\university-thesis-management
   ```
2. Spin up the containers:
   ```bash
   docker compose up --build
   ```
3. Docker will automatically pull the PostgreSQL alpine image, build the local Go backend, build the local Vue.js environment, load the [init.sql](file:///C:/Users/ilnur/.gemini/antigravity/scratch/university-thesis-management/database/init.sql) database seeding scripts, and launch the ports.

### 1.3 Port Allocations
Once running, you can access the components at the following local host addresses:
- **Frontend SPA Client**: [http://localhost:5173](http://localhost:5173)
- **Backend REST API**: [http://localhost:8080](http://localhost:8080)
- **PostgreSQL Database**: Port `5432`

---

## 2. Default Test Accounts

All accounts are pre-seeded with the password: **`password123`**.

| Role Name | Login Email | Account Name |
| :--- | :--- | :--- |
| **Administrator** | `admin@aitu.edu.kz` | Bakgeldi Alkhabay |
| **Supervisor** | `supervisor@aitu.edu.kz` | Vasily Abramov |
| **Reviewer** | `reviewer@aitu.edu.kz` | Dmitry Ivanov |
| **Student** | `student@aitu.edu.kz` | Ilnur Saipiev |

*Note: You can easily toggle between these profiles using the **Quick Role Switcher** dropdown in the header during testing.*

---

## 3. User Roles Manual

### 3.1 Student Workflow
1. **Topic Selection**: Go to the **Thesis Topics** tab, find an available topic, and click "Claim Topic". Alternatively, propose a custom topic using the "Propose Custom Topic" button.
2. **Track Milestones**: On your **Dashboard**, view the progress bar. As your submissions are approved by supervisors, the milestones will turn green.
3. **Submissions**: Click **Submissions** tab to upload your thesis proposal, midterm progress report, draft thesis, or final thesis. Files must be in PDF or Word format.

### 3.2 Supervisor Workflow
1. **Manage Proposals**: In the **Dashboard**, view pending claims and click "Approve" to assign yourself as the student's supervisor.
2. **Review Work**: Go to the **Submissions** tab, click "Download" to view a student's file, and then click "Review" to submit comments, give a score, and approve or request revisions.

### 3.3 Reviewer Workflow
1. **Evaluate Drafts**: Go to the **Submissions** tab, download the student's draft/final work, and log review feedback.
2. **Defense Scoring**: On the **Defense Schedule** tab, log pre-defense scores (0-100) based on university grading criteria.

### 3.4 Administrator Workflow
1. **Manage Assignments**: Go to the **Manage Assignments** tab to link students, supervisors, and reviewers together for the academic year.
2. **Defense Scheduling**: Go to the **Defense Schedule** tab to schedule dates, select rooms/links, and assign committee panels.
3. **Analytics Reports**: View completion statistics, milestone splits, and supervisor workloads in the **Analytics Reports** tab.
