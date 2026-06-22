# Test Plan, Test Cases, and Test Report

This document details the testing procedures, test cases, and results for the validation of the University Final-Year Project Management System (UFPMS).

---

## 1. Test Plan

### 1.1 Scope of Testing
The test plan covers functional validation of the core workflows in UFPMS:
- **Authentication and Session Control**: JWT validation, login validation, and Role-Based Access Control (RBAC).
- **Thesis Topic Management**: Creation, claiming, and approval workflows.
- **Document Submission**: File type filtering, versioning, and upload validation.
- **Review and Feedback**: Grading, review comments, and milestone progressions.
- **Defense Scheduling & Evaluation**: Date/time allocations, committee grading, and average pass/fail formulas.

### 1.2 Test Environment
- **OS**: Windows (Host running Docker engine)
- **Database**: PostgreSQL 16
- **Server**: Go (Golang) REST API
- **Client**: Vue.js 3 Web Application

---

## 2. Test Cases

| Test Case ID | Feature Area | Description | Input / Steps | Expected Result | Status |
|:---|:---|:---|:---|:---|:---|
| **TC-101** | Authentication | Attempt login with unregistered credentials | Email: `fake@aitu.edu.kz`<br>Password: `wrongpass` | API returns HTTP 401 Unauthorized; UI displays error message | **PASSED** |
| **TC-102** | Authentication | Login with correct pre-seeded Student credentials | Email: `student@aitu.edu.kz`<br>Password: `password123` | API returns JWT token and user object; student workspace loads | **PASSED** |
| **TC-103** | RBAC Middleware | Access Admin reports endpoint as a Student | GET `/api/reports` with Student JWT | API returns HTTP 403 Forbidden; access is blocked | **PASSED** |
| **TC-104** | Topic Claim | Student claims an available thesis topic | Click "Claim Topic" on "AI-assisted Plagiarism Risk Analyzer" | Topic status shifts to `pending`, student ID is associated | **PASSED** |
| **TC-105** | Topic Approval | Supervisor approves student's pending topic claim | Login as supervisor; Click "Approve" on pending student topic | Topic status shifts to `approved`; student milestones initialize | **PASSED** |
| **TC-106** | File Security | Upload non-permitted file format as a submission | Attempt uploading `malware.exe` for thesis draft | API returns HTTP 400 Bad Request; upload rejected | **PASSED** |
| **TC-107** | Document Versioning | Student uploads second version of Proposal | Upload `proposal_updated.pdf` for Proposal type | Version increments to `v2`; previous `v1` file remains intact | **PASSED** |
| **TC-108** | Milestone Track | Reviewer approves draft submission with comments | Submit review: Approved, score 80 | Milestone "Draft Submission" status automatically marks as `completed` | **PASSED** |
| **TC-109** | Defense Scheduling | Admin schedules a final thesis defense | Select student; set date, room 403, and committee members | Defense record created in DB; Milestone "Defense Preparation" completes | **PASSED** |
| **TC-110** | Grading Module | Calculate average score and final pass status | Committee logs scores: 90, 80, 85 | Average score calculated as 85.0; Final verdict outputs "Pass" | **PASSED** |

---

## 3. Test Report & Summary

Testing was executed within containerized environments using local API testing suites and browser verification.

### 3.1 Results Summary
- **Total Test Cases**: 10
- **Passed**: 10
- **Failed**: 0
- **Pass Rate**: 100%

### 3.2 Audit Log Validation
Audit trail table verifies that all critical write operations (registers, logins, uploads, approvals, and evaluations) successfully trigger audit entries containing:
- User ID
- Triggered action code (e.g. `UPLOAD_SUBMISSION`)
- Description details
- Client IP Address
- Timestamps
