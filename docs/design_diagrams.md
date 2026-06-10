# System Design & Architecture Diagrams

This document contains visual diagrams mapping out the system architecture, use cases, and database structure for the University Final-Year Project Management System (UFPMS).

---

## 1. System Architecture Diagram

Below is the containerized high-level system architecture outlining how components interact:

```mermaid
graph TD
    subgraph Client_Tier [Client Tier - Frontend Vue.js]
        Browser[Web Browser]
        UI[Vue.js 3 SPA]
        Styles[Vanilla CSS Theme]
        Browser --> UI
        UI --> Styles
    end

    subgraph API_Gateway_Tier [Application Tier - Go Backend]
        API[Go REST API Server]
        Auth[JWT Middleware / bcrypt]
        Routes[Router - Auth / Topics / Submissions / Admin]
        Handlers[Controller Handlers]
        
        API --> Auth
        Auth --> Routes
        Routes --> Handlers
    end

    subgraph Data_Tier [Data & Storage Tier]
        DB[(PostgreSQL Database)]
        Storage[Docker Volume - Uploaded PDF Docs]
        
        Handlers -->|SQL/GORM| DB
        Handlers -->|Write Files| Storage
    end

    UI -->|JSON over HTTP| API
```

---

## 2. Entity-Relationship (ER) Diagram

The relational database model designed to track the thesis lifecycle is structured as follows:

```mermaid
erDiagram
    USERS {
        int id PK
        string email UK
        string password_hash
        string first_name
        string last_name
        string role "student / supervisor / reviewer / admin"
        string created_at
    }

    TOPICS {
        int id PK
        string title
        string description
        string status "available / pending / approved"
        int student_id FK "nullable"
        int supervisor_id FK "nullable"
        string created_at
    }

    ASSIGNMENTS {
        int id PK
        int student_id FK "UK"
        int supervisor_id FK
        int reviewer_id FK "nullable"
        string academic_year
    }

    MILESTONES {
        int id PK
        int student_id FK
        string name "Topic Approval / Literature Review / Proposal / etc"
        string status "pending / active / completed"
        string completed_at "nullable"
    }

    SUBMISSIONS {
        int id PK
        int student_id FK
        string title
        string file_type "proposal / draft / final"
        string file_path
        int version
        string created_at
    }

    REVIEWS {
        int id PK
        int submission_id FK
        int reviewer_id FK "supervisor or reviewer ID"
        string comments
        int score "nullable"
        string status "approved / revision_requested"
        string created_at
    }

    DEFENSES {
        int id PK
        int student_id FK "UK"
        string defense_date
        string location "Room number or meeting link"
        string committee_members "JSON/Comma-delimited string"
    }

    EVALUATIONS {
        int id PK
        int defense_id FK
        int evaluator_id FK "committee user ID"
        int score
        string comments
    }

    AUDIT_LOGS {
        int id PK
        int user_id FK "nullable"
        string action "e.g. AUTH_LOGIN, UPLOAD_SUBMISSION"
        string details
        string ip_address
        string created_at
    }

    USERS ||--o| TOPICS : "manages/submits"
    USERS ||--o| ASSIGNMENTS : "assigned"
    USERS ||--o| MILESTONES : "tracks"
    USERS ||--o| SUBMISSIONS : "uploads"
    USERS ||--o| REVIEWS : "writes"
    USERS ||--o| AUDIT_LOGS : "triggers"
    
    TOPICS ||--o| ASSIGNMENTS : "linked to"
    SUBMISSIONS ||--o| REVIEWS : "evaluated_by"
    USERS ||--o| DEFENSES : "defends"
    DEFENSES ||--o| EVALUATIONS : "receives"
```

---

## 3. Use Case Diagram

The primary interactions between users and the system are outlined below:

```mermaid
leftToRightDirection
graph TD
    Student((Student))
    Supervisor((Supervisor))
    Reviewer((Reviewer))
    Admin((Administrator))

    subgraph System_Use_Cases [UFPMS Use Cases]
        UC_Login(Login & Manage Profile)
        UC_Topics(Browse & Propose Topics)
        UC_ApproveTopic(Approve / Reject Topics)
        UC_Assignments(Assign Supervisors & Reviewers)
        UC_Milestones(Track Milestone Progress)
        UC_Submit(Upload Documents & View Feedback)
        UC_Review(Leave Comments & Grade Drafts)
        UC_Schedule(Schedule Defenses & Committee)
        UC_Evaluate(Log Defense Scores)
        UC_Reports(Generate Workload & Completion Reports)
    end

    Student --> UC_Login
    Student --> UC_Topics
    Student --> UC_Milestones
    Student --> UC_Submit

    Supervisor --> UC_Login
    Supervisor --> UC_Topics
    Supervisor --> UC_ApproveTopic
    Supervisor --> UC_Milestones
    Supervisor --> UC_Review

    Reviewer --> UC_Login
    Reviewer --> UC_Review
    Reviewer --> UC_Evaluate

    Admin --> UC_Login
    Admin --> UC_Topics
    Admin --> UC_Assignments
    Admin --> UC_Schedule
    Admin --> UC_Evaluate
    Admin --> UC_Reports
```
