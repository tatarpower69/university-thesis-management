package models

import (
	"time"
)

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"` // never return password hash in JSON
	FirstName    string    `gorm:"not null" json:"first_name"`
	LastName     string    `gorm:"not null" json:"last_name"`
	Role         string    `gorm:"not null" json:"role"` // student, supervisor, reviewer, admin
	CreatedAt    time.Time `json:"created_at"`
}

type Topic struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Title        string    `gorm:"not null" json:"title"`
	Description  string    `gorm:"type:text;not null" json:"description"`
	Status       string    `gorm:"default:'available'" json:"status"` // available, pending, approved
	StudentID    *uint     `json:"student_id,omitempty"`
	Student      *User     `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	SupervisorID *uint     `json:"supervisor_id,omitempty"`
	Supervisor   *User     `gorm:"foreignKey:SupervisorID" json:"supervisor,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Assignment struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	StudentID    uint   `gorm:"uniqueIndex;not null" json:"student_id"`
	Student      User   `gorm:"foreignKey:StudentID" json:"student"`
	SupervisorID uint   `gorm:"not null" json:"supervisor_id"`
	Supervisor   User   `gorm:"foreignKey:SupervisorID" json:"supervisor"`
	ReviewerID   *uint  `json:"reviewer_id"`
	Reviewer     *User  `gorm:"foreignKey:ReviewerID" json:"reviewer,omitempty"`
	AcademicYear string `gorm:"not null" json:"academic_year"`
}

type Milestone struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	StudentID   uint       `gorm:"uniqueIndex:idx_student_milestone;not null" json:"student_id"`
	Name        string     `gorm:"uniqueIndex:idx_student_milestone;not null" json:"name"`
	Status      string     `gorm:"default:'pending'" json:"status"` // pending, active, completed
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type Submission struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	StudentID uint      `gorm:"not null" json:"student_id"`
	Student   User      `gorm:"foreignKey:StudentID" json:"-"`
	Title     string    `gorm:"not null" json:"title"`
	FileType  string    `gorm:"not null" json:"file_type"` // proposal, progress_report, draft, final
	FilePath  string    `gorm:"not null" json:"file_path"`
	Version   int       `gorm:"default:1" json:"version"`
	CreatedAt time.Time `json:"created_at"`
}

type Review struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	SubmissionID uint       `gorm:"not null" json:"submission_id"`
	Submission   Submission `gorm:"foreignKey:SubmissionID" json:"-"`
	ReviewerID   uint       `gorm:"not null" json:"reviewer_id"`
	Reviewer     User       `gorm:"foreignKey:ReviewerID" json:"reviewer"`
	Comments     string     `gorm:"type:text;not null" json:"comments"`
	Score        *int       `json:"score,omitempty"`
	Status       string     `gorm:"not null" json:"status"` // approved, revision_requested
	CreatedAt    time.Time  `json:"created_at"`
}

type Defense struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	StudentID        uint      `gorm:"uniqueIndex;not null" json:"student_id"`
	Student          User      `gorm:"foreignKey:StudentID" json:"student"`
	DefenseDate      time.Time `gorm:"not null" json:"defense_date"`
	Location         string    `gorm:"not null" json:"location"`
	CommitteeMembers string    `gorm:"type:text;not null" json:"committee_members"` // comma separated names
}

type Evaluation struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	DefenseID   uint    `gorm:"uniqueIndex:idx_defense_evaluator;not null" json:"defense_id"`
	EvaluatorID uint    `gorm:"uniqueIndex:idx_defense_evaluator;not null" json:"evaluator_id"`
	Evaluator   User    `gorm:"foreignKey:EvaluatorID" json:"evaluator"`
	Score       int     `gorm:"not null" json:"score"`
	Comments    string  `gorm:"type:text" json:"comments"`
}

type AuditLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    *uint     `json:"user_id,omitempty"`
	User      *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Action    string    `gorm:"not null" json:"action"`
	Details   string    `json:"details"`
	IPAddress string    `json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
}
