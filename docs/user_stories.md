# User Stories

Here are the agile user stories for the University Final-Year Project Management System (UFPMS).

## 1. Student User Stories

- **US-101: Topic Selection**
  - *As a* Student,
  - *I want to* browse a list of academic topics proposed by supervisors,
  - *So that* I can find and request a topic that matches my research interest.
  - **Acceptance Criteria**:
    - List shows topic title, description, supervisor name, and current status.
    - Click "Request Claim" sends request to supervisor.
    - Topic becomes "Pending" for this student.

- **US-102: Custom Topic Proposal**
  - *As a* Student,
  - *I want to* submit a custom topic proposal with description and target supervisor,
  - *So that* I can work on a unique project idea.
  - **Acceptance Criteria**:
    - Form fields: Title, description, supervisor selector.
    - Submitting alerts the supervisor and adds a pending topic to the student's dashboard.

- **US-103: Document Uploading**
  - *As a* Student,
  - *I want to* upload my draft thesis, proposal, or progress report,
  - *So that* my supervisor can review my progress.
  - **Acceptance Criteria**:
    - Supports PDF and Word files.
    - Stores file with timestamp, version number (v1, v2, etc.), and file type.

- **US-104: Milestone Tracker**
  - *As a* Student,
  - *I want to* visually see my progress along the 7 academic milestones,
  - *So that* I know what documents are due and what remains before the defense.
  - **Acceptance Criteria**:
    - Progress bar shows green for completed milestones, blue for current, gray for future.

---

## 2. Supervisor User Stories

- **US-201: Topic Creation**
  - *As a* Supervisor,
  - *I want to* create and publish new thesis topics,
  - *So that* students can view and apply for them.
  - **Acceptance Criteria**:
    - Input title, description, and key skills required.

- **US-202: Proposal Review**
  - *As a* Supervisor,
  - *I want to* approve or reject student topic claims and custom proposals,
  - *So that* I can control my student list and research direction.
  - **Acceptance Criteria**:
    - Supervisor sees a list of pending requests.
    - Buttons to "Approve" (binds student to topic/supervisor) or "Reject" (with comment).

- **US-203: Milestone Evaluation**
  - *As a* Supervisor,
  - *I want to* view student submissions, download files, and write reviews,
  - *So that* I can guide them and sign off on completed milestones.
  - **Acceptance Criteria**:
    - Can download specific versions.
    - Review interface: text comment + "Approve / Request Revision" status.

---

## 3. Reviewer User Stories

- **US-301: Evaluation**
  - *As a* Reviewer,
  - *I want to* examine final thesis submissions and upload a written review,
  - *So that* I can evaluate the student's work academically.
  - **Acceptance Criteria**:
    - Reviewer dashboard lists students assigned by Admin.
    - Interface to write a structured review and give a pre-defense score (0-100).

---

## 4. Administrator User Stories

- **US-401: User Management**
  - *As an* Admin,
  - *I want to* create, edit, or delete users and assign roles (Student, Supervisor, Reviewer, Admin),
  - *So that* the user registry is kept up to date.
  - **Acceptance Criteria**:
    - Admin panel with User CRUD.

- **US-402: Student Assignments**
  - *As an* Admin,
  - *I want to* assign/reassign students to supervisors and reviewers,
  - *So that* I can balance workloads and ensure proper grading.
  - **Acceptance Criteria**:
    - Table mapping Students to Supervisors and Reviewers.
    - Workload indicators showing how many students each supervisor is monitoring.

- **US-403: Defense Scheduling**
  - *As an* Admin,
  - *I want to* schedule defense dates, times, rooms, and assign committee panels,
  - *So that* final evaluations can take place systematically.
  - **Acceptance Criteria**:
    - Schedule forms: Date, time slots, physical room number or online link, committee members.

- **US-404: Reporting and Analytics**
  - *As an* Admin,
  - *I want to* see summary charts and metrics of student progress and grades,
  - *So that* I can report statistics to the university dean.
  - **Acceptance Criteria**:
    - Display graphs of completion rates, score distributions, and pass/fail rates.
