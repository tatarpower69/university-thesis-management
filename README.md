# University Final-Year Project Management System
## AITU Military Department — Astana IT University

A full-stack web application for automating the management of graduation projects, diploma works, and thesis supervision. Developed as part of the industrial practice assignment for the Military Department of Astana IT University.

**Student:** Сайпиев Ильнур Ринатович, SE-2439  
**Practice Period:** 08.06.2026 – 24.06.2026  
**Supervisor:** Абрамов В.М.

---

## Tech Stack

| Layer | Technology |
|:------|:-----------|
| Frontend | Vue.js 3 + Vite + Vanilla CSS |
| Backend | Go (Golang) + Gin-Gonic |
| Database | PostgreSQL 16 |
| Auth | JWT (golang-jwt/jwt v5) + bcrypt |
| ORM | GORM |
| Deploy | Docker + Docker Compose |
| API Spec | OpenAPI (Swagger) 3.0 |

---

## Features

- **4 User Roles**: Student, Supervisor, Reviewer, Administrator
- **JWT Authentication** with Role-Based Access Control (RBAC)
- **Thesis Topic Management**: Browse, propose, claim, approve
- **7-Stage Milestone Tracker** with animated visual progress bar
- **Versioned Document Submissions** (PDF/DOCX, auto-versioning)
- **Review & Feedback System** with score tracking
- **Defense Scheduling** with committee assignment
- **Grading Module**: average scores, Pass/Fail calculation
- **Admin Analytics**: supervisor workload, milestone distributions
- **Audit Logging** for all critical operations
- **Quick Role Switcher** for easy demo/evaluation

---

## Running the Application

### Prerequisites
- Docker Desktop installed and running

### Start all services
```bash
docker compose up --build
```

### Access Points
| Service | URL |
|:--------|:----|
| **Frontend (Vue.js)** | http://localhost:5173 |
| **Backend REST API** | http://localhost:8080 |
| **PostgreSQL DB** | localhost:5432 |

---

## Default Demo Accounts

All accounts use password: **`password123`**

| Role | Email |
|:-----|:------|
| Administrator | admin@aitu.edu.kz |
| Supervisor | supervisor@aitu.edu.kz |
| Reviewer | reviewer@aitu.edu.kz |
| Student | student@aitu.edu.kz |

---

## Project Structure

```
university-thesis-management/
├── backend/                # Go REST API Server
│   ├── cmd/server/         # Entry point (main.go)
│   ├── internal/
│   │   ├── auth/           # JWT + bcrypt + RBAC middleware
│   │   ├── config/         # Database connection
│   │   ├── handlers/       # REST API controllers
│   │   └── models/         # GORM database models
│   ├── Dockerfile
│   └── go.mod
├── frontend/               # Vue.js 3 SPA
│   ├── src/
│   │   ├── App.vue         # Main application
│   │   └── assets/main.css # Dark glassmorphism theme
│   ├── Dockerfile
│   └── package.json
├── database/
│   └── init.sql            # Schema + seed data
├── docs/
│   ├── srs.md              # Software Requirements Specification
│   ├── user_stories.md     # User Stories
│   ├── design_diagrams.md  # ER, Use Case, Architecture diagrams
│   ├── api_spec.yaml       # Swagger/OpenAPI specification
│   ├── test_report.md      # Test Plan, Cases, and Report
│   ├── user_manual.md      # User Manual and Deployment Guide
│   └── practice_report.md  # Practice Report (RU)
└── docker-compose.yml      # Orchestration config
```

---

## API Documentation

Full OpenAPI specification available in [`docs/api_spec.yaml`](docs/api_spec.yaml).

Key endpoints:
- `POST /api/auth/login` — Authenticate
- `GET /api/topics` — List thesis topics
- `POST /api/submissions` — Upload document
- `GET /api/students/:id/milestones` — Get milestone progress
- `POST /api/defenses` — Schedule defense
- `GET /api/reports` — Admin analytics

---

## Documentation

| Document | Path |
|:---------|:-----|
| SRS | [docs/srs.md](docs/srs.md) |
| User Stories | [docs/user_stories.md](docs/user_stories.md) |
| ER & Use Case Diagrams | [docs/design_diagrams.md](docs/design_diagrams.md) |
| API Specification | [docs/api_spec.yaml](docs/api_spec.yaml) |
| Test Report | [docs/test_report.md](docs/test_report.md) |
| User Manual | [docs/user_manual.md](docs/user_manual.md) |
| Practice Report | [docs/practice_report.md](docs/practice_report.md) |

---

## License

Developed for academic purposes — Astana IT University, Military Department, 2026.
