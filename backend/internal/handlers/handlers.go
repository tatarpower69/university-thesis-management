package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"university-thesis-management/backend/internal/auth"
	"university-thesis-management/backend/internal/config"
	"university-thesis-management/backend/internal/models"
)

// Helper to log audit actions
func logAudit(c *gin.Context, action, details string) {
	db := config.DB
	ip := c.ClientIP()
	var userIDPtr *uint
	if val, exists := c.Get("userID"); exists {
		uid := val.(uint)
		userIDPtr = &uid
	}
	entry := models.AuditLog{
		UserID:    userIDPtr,
		Action:    action,
		Details:   details,
		IPAddress: ip,
	}
	db.Create(&entry)
}

// Helper to initialize milestones for a student
func initMilestones(db *gorm.DB, studentID uint) {
	names := []string{
		"Topic Approval",
		"Literature Review",
		"Proposal Submission",
		"Midterm Progress Review",
		"Draft Submission",
		"Final Submission",
		"Defense Preparation",
	}
	for _, name := range names {
		var m models.Milestone
		err := db.Where("student_id = ? AND name = ?", studentID, name).First(&m).Error
		if err != nil {
			m = models.Milestone{
				StudentID: studentID,
				Name:      name,
				Status:    "pending",
			}
			db.Create(&m)
		}
	}
}

// -------------------------------------------------------------
// Authentication & Users Handlers
// -------------------------------------------------------------

func Register(c *gin.Context) {
	db := config.DB
	var input struct {
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password" binding:"required,min=6"`
		FirstName string `json:"first_name" binding:"required"`
		LastName  string `json:"last_name" binding:"required"`
		Role      string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var existing models.User
	if err := db.Where("email = ?", input.Email).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email is already registered"})
		return
	}
	hashed, err := auth.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encrypt password"})
		return
	}
	newUser := models.User{
		Email:        input.Email,
		PasswordHash: hashed,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		Role:         input.Role,
	}
	if err := db.Create(&newUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}
	logAudit(c, "USER_REGISTER", fmt.Sprintf("Registered user ID: %d, Role: %s", newUser.ID, newUser.Role))
	token, _ := auth.GenerateToken(newUser.ID, newUser.Email, newUser.Role)
	c.JSON(http.StatusCreated, gin.H{"token": token, "user": newUser})
}

func Login(c *gin.Context) {
	db := config.DB
	var input struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var user models.User
	if err := db.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}
	if !auth.CheckPasswordHash(input.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}
	token, err := auth.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate session"})
		return
	}
	logAudit(c, "USER_LOGIN", fmt.Sprintf("Logged in user ID: %d", user.ID))
	c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}

func GetMe(c *gin.Context) {
	db := config.DB
	userID := c.MustGet("userID").(uint)
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User profile not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func GetUsers(c *gin.Context) {
	db := config.DB
	var users []models.User
	role := c.Query("role")
	query := db.Order("id asc")
	if role != "" {
		query = query.Where("role = ?", role)
	}
	query.Find(&users)
	c.JSON(http.StatusOK, users)
}

// -------------------------------------------------------------
// Thesis Topics Handlers
// -------------------------------------------------------------

func GetTopics(c *gin.Context) {
	db := config.DB
	var topics []models.Topic
	db.Preload("Student").Preload("Supervisor").Find(&topics)
	c.JSON(http.StatusOK, topics)
}

func CreateTopic(c *gin.Context) {
	db := config.DB
	role := c.MustGet("userRole").(string)
	userID := c.MustGet("userID").(uint)
	var input struct {
		Title        string `json:"title" binding:"required"`
		Description  string `json:"description" binding:"required"`
		SupervisorID *uint  `json:"supervisor_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	topic := models.Topic{Title: input.Title, Description: input.Description}
	if role == "student" {
		topic.StudentID = &userID
		topic.Status = "pending"
		if input.SupervisorID != nil {
			topic.SupervisorID = input.SupervisorID
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Supervisor ID is required for custom proposals"})
			return
		}
	} else if role == "supervisor" {
		topic.SupervisorID = &userID
		topic.Status = "available"
	} else if role == "admin" {
		topic.Status = "available"
		if input.SupervisorID != nil {
			topic.SupervisorID = input.SupervisorID
		}
	}
	if err := db.Create(&topic).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create topic"})
		return
	}
	logAudit(c, "TOPIC_CREATE", fmt.Sprintf("Topic created ID: %d, Status: %s", topic.ID, topic.Status))
	c.JSON(http.StatusCreated, topic)
}

func ApproveTopic(c *gin.Context) {
	db := config.DB
	topicID := c.Param("id")
	userID := c.MustGet("userID").(uint)
	role := c.MustGet("userRole").(string)
	var input struct {
		Approved bool `json:"approved"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var topic models.Topic
	if err := db.First(&topic, topicID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Topic not found"})
		return
	}
	if role != "admin" && (topic.SupervisorID == nil || *topic.SupervisorID != userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		return
	}
	if input.Approved {
		topic.Status = "approved"
		if topic.StudentID != nil && topic.SupervisorID != nil {
			var ass models.Assignment
			db.Where("student_id = ?", *topic.StudentID).First(&ass)
			ass.StudentID = *topic.StudentID
			ass.SupervisorID = *topic.SupervisorID
			ass.AcademicYear = "2026-2027"
			db.Save(&ass)
			initMilestones(db, *topic.StudentID)
			db.Model(&models.Milestone{}).
				Where("student_id = ? AND name = ?", *topic.StudentID, "Topic Approval").
				Updates(map[string]interface{}{"status": "completed", "completed_at": time.Now()})
		}
	} else {
		topic.Status = "available"
		topic.StudentID = nil
	}
	db.Save(&topic)
	logAudit(c, "TOPIC_DECISION", fmt.Sprintf("Approved: %v for Topic ID: %d", input.Approved, topic.ID))
	c.JSON(http.StatusOK, topic)
}

func ClaimTopic(c *gin.Context) {
	db := config.DB
	topicID := c.Param("id")
	studentID := c.MustGet("userID").(uint)
	var topic models.Topic
	if err := db.First(&topic, topicID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Topic not found"})
		return
	}
	if topic.Status != "available" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Topic is not available for claim"})
		return
	}
	topic.StudentID = &studentID
	topic.Status = "pending"
	db.Save(&topic)
	logAudit(c, "TOPIC_CLAIM", fmt.Sprintf("Student claimed Topic ID: %d", topic.ID))
	c.JSON(http.StatusOK, topic)
}

// -------------------------------------------------------------
// Assignments Handlers
// -------------------------------------------------------------

func GetAssignments(c *gin.Context) {
	db := config.DB
	var assignments []models.Assignment
	db.Preload("Student").Preload("Supervisor").Preload("Reviewer").Find(&assignments)
	c.JSON(http.StatusOK, assignments)
}

func CreateAssignment(c *gin.Context) {
	db := config.DB
	var input struct {
		StudentID    uint   `json:"student_id" binding:"required"`
		SupervisorID uint   `json:"supervisor_id" binding:"required"`
		ReviewerID   *uint  `json:"reviewer_id"`
		AcademicYear string `json:"academic_year" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var ass models.Assignment
	db.Where("student_id = ?", input.StudentID).First(&ass)
	ass.StudentID = input.StudentID
	ass.SupervisorID = input.SupervisorID
	ass.ReviewerID = input.ReviewerID
	ass.AcademicYear = input.AcademicYear
	if err := db.Save(&ass).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create assignment"})
		return
	}
	initMilestones(db, input.StudentID)
	logAudit(c, "ASSIGNMENT_CREATE", fmt.Sprintf("Assigned Student: %d to Supervisor: %d", input.StudentID, input.SupervisorID))
	c.JSON(http.StatusOK, ass)
}

// -------------------------------------------------------------
// Milestones Handlers
// -------------------------------------------------------------

func GetStudentMilestones(c *gin.Context) {
	db := config.DB
	studentIDStr := c.Param("id")
	studentID, err := strconv.ParseUint(studentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}
	initMilestones(db, uint(studentID))
	var milestones []models.Milestone
	db.Where("student_id = ?", studentID).Order("id asc").Find(&milestones)
	c.JSON(http.StatusOK, milestones)
}

// -------------------------------------------------------------
// Submissions Handlers (Document Upload)
// -------------------------------------------------------------

func CreateSubmission(c *gin.Context) {
	db := config.DB
	studentID := c.MustGet("userID").(uint)
	title := c.PostForm("title")
	fileType := c.PostForm("file_type")
	if title == "" || fileType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title and file_type are required"})
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File upload is required"})
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".pdf" && ext != ".docx" && ext != ".doc" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only PDF or DOC/DOCX documents are permitted"})
		return
	}
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create uploads directory"})
		return
	}
	var maxVersion int
	row := db.Model(&models.Submission{}).
		Where("student_id = ? AND file_type = ?", studentID, fileType).
		Select("COALESCE(MAX(version), 0)").Row()
	row.Scan(&maxVersion)
	version := maxVersion + 1
	filename := fmt.Sprintf("stud_%d_%s_v%d%s", studentID, fileType, version, ext)
	filePath := filepath.Join(uploadDir, filename)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}
	sub := models.Submission{
		StudentID: studentID,
		Title:     title,
		FileType:  fileType,
		FilePath:  filePath,
		Version:   version,
	}
	if err := db.Create(&sub).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record submission"})
		return
	}
	targetMilestone := ""
	switch fileType {
	case "proposal":
		targetMilestone = "Proposal Submission"
	case "progress_report":
		targetMilestone = "Midterm Progress Review"
	case "draft":
		targetMilestone = "Draft Submission"
	case "final":
		targetMilestone = "Final Submission"
	}
	if targetMilestone != "" {
		db.Model(&models.Milestone{}).
			Where("student_id = ? AND name = ?", studentID, targetMilestone).
			Updates(map[string]interface{}{"status": "active"})
	}
	logAudit(c, "UPLOAD_SUBMISSION", fmt.Sprintf("Uploaded %s v%d path: %s", fileType, version, filePath))
	c.JSON(http.StatusCreated, sub)
}

func GetSubmissions(c *gin.Context) {
	db := config.DB
	var subs []models.Submission
	role := c.MustGet("userRole").(string)
	userID := c.MustGet("userID").(uint)
	query := db.Order("id desc")
	if role == "student" {
		query = query.Where("student_id = ?", userID)
	} else if role == "supervisor" {
		var studIDs []uint
		db.Model(&models.Assignment{}).Where("supervisor_id = ?", userID).Pluck("student_id", &studIDs)
		query = query.Where("student_id IN (?)", studIDs)
	} else if role == "reviewer" {
		var studIDs []uint
		db.Model(&models.Assignment{}).Where("reviewer_id = ?", userID).Pluck("student_id", &studIDs)
		query = query.Where("student_id IN (?)", studIDs)
	}
	query.Find(&subs)
	c.JSON(http.StatusOK, subs)
}

func DownloadSubmission(c *gin.Context) {
	db := config.DB
	id := c.Param("id")
	var sub models.Submission
	if err := db.First(&sub, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Submission not found"})
		return
	}
	c.File(sub.FilePath)
}

// -------------------------------------------------------------
// Reviews & Feedback Handlers
// -------------------------------------------------------------

func CreateReview(c *gin.Context) {
	db := config.DB
	reviewerID := c.MustGet("userID").(uint)
	var input struct {
		SubmissionID uint   `json:"submission_id" binding:"required"`
		Comments     string `json:"comments" binding:"required"`
		Score        *int   `json:"score"`
		Status       string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var sub models.Submission
	if err := db.First(&sub, input.SubmissionID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Submission not found"})
		return
	}
	review := models.Review{
		SubmissionID: input.SubmissionID,
		ReviewerID:   reviewerID,
		Comments:     input.Comments,
		Score:        input.Score,
		Status:       input.Status,
	}
	if err := db.Create(&review).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create review"})
		return
	}
	targetMilestone := ""
	switch sub.FileType {
	case "proposal":
		targetMilestone = "Proposal Submission"
	case "progress_report":
		targetMilestone = "Midterm Progress Review"
	case "draft":
		targetMilestone = "Draft Submission"
	case "final":
		targetMilestone = "Final Submission"
	}
	if targetMilestone != "" {
		mStatus := "active"
		var compAt *time.Time
		if input.Status == "approved" {
			mStatus = "completed"
			now := time.Now()
			compAt = &now
		}
		db.Model(&models.Milestone{}).
			Where("student_id = ? AND name = ?", sub.StudentID, targetMilestone).
			Updates(map[string]interface{}{"status": mStatus, "completed_at": compAt})
	}
	logAudit(c, "REVIEW_SUBMISSION", fmt.Sprintf("Reviewed Submission ID: %d, Status: %s", sub.ID, input.Status))
	c.JSON(http.StatusCreated, review)
}

func GetReviews(c *gin.Context) {
	db := config.DB
	subID := c.Query("submission_id")
	var reviews []models.Review
	query := db.Preload("Reviewer")
	if subID != "" {
		query = query.Where("submission_id = ?", subID)
	}
	query.Find(&reviews)
	c.JSON(http.StatusOK, reviews)
}

// -------------------------------------------------------------
// Defense Scheduling Handlers
// -------------------------------------------------------------

func GetDefenses(c *gin.Context) {
	db := config.DB
	var defenses []models.Defense
	db.Preload("Student").Find(&defenses)
	c.JSON(http.StatusOK, defenses)
}

func CreateDefense(c *gin.Context) {
	db := config.DB
	var input struct {
		StudentID        uint   `json:"student_id" binding:"required"`
		DefenseDate      string `json:"defense_date" binding:"required"`
		Location         string `json:"location" binding:"required"`
		CommitteeMembers string `json:"committee_members" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	parsedTime, err := time.Parse(time.RFC3339, input.DefenseDate)
	if err != nil {
		parsedTime, err = time.Parse("2006-01-02T15:04:05", input.DefenseDate)
		if err != nil {
			parsedTime, err = time.Parse("2006-01-02 15:04", input.DefenseDate)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format, use ISO8601"})
				return
			}
		}
	}
	var df models.Defense
	db.Where("student_id = ?", input.StudentID).First(&df)
	df.StudentID = input.StudentID
	df.DefenseDate = parsedTime
	df.Location = input.Location
	df.CommitteeMembers = input.CommitteeMembers
	if err := db.Save(&df).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to schedule defense"})
		return
	}
	db.Model(&models.Milestone{}).
		Where("student_id = ? AND name = ?", input.StudentID, "Defense Preparation").
		Updates(map[string]interface{}{"status": "completed", "completed_at": time.Now()})
	logAudit(c, "SCHEDULE_DEFENSE", fmt.Sprintf("Scheduled defense for student: %d", input.StudentID))
	c.JSON(http.StatusOK, df)
}

// -------------------------------------------------------------
// Evaluations Handlers (Grading)
// -------------------------------------------------------------

func CreateEvaluation(c *gin.Context) {
	db := config.DB
	evaluatorID := c.MustGet("userID").(uint)
	var input struct {
		DefenseID uint   `json:"defense_id" binding:"required"`
		Score     int    `json:"score" binding:"required,min=0,max=100"`
		Comments  string `json:"comments"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var df models.Defense
	if err := db.First(&df, input.DefenseID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Defense schedule not found"})
		return
	}
	var ev models.Evaluation
	db.Where("defense_id = ? AND evaluator_id = ?", input.DefenseID, evaluatorID).First(&ev)
	ev.DefenseID = input.DefenseID
	ev.EvaluatorID = evaluatorID
	ev.Score = input.Score
	ev.Comments = input.Comments
	if err := db.Save(&ev).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to log score"})
		return
	}
	logAudit(c, "SUBMIT_EVALUATION", fmt.Sprintf("Evaluated Defense: %d, Score: %d", input.DefenseID, input.Score))
	c.JSON(http.StatusOK, ev)
}

func GetEvaluations(c *gin.Context) {
	db := config.DB
	defenseID := c.Query("defense_id")
	var evs []models.Evaluation
	query := db.Preload("Evaluator")
	if defenseID != "" {
		query = query.Where("defense_id = ?", defenseID)
	}
	query.Find(&evs)
	c.JSON(http.StatusOK, evs)
}

// -------------------------------------------------------------
// Reporting & Analytics Handlers
// -------------------------------------------------------------

func GetReports(c *gin.Context) {
	db := config.DB

	type MilestoneStat struct {
		Name   string `json:"name"`
		Status string `json:"status"`
		Count  int64  `json:"count"`
	}
	var mStats []MilestoneStat
	db.Model(&models.Milestone{}).
		Select("name, status, count(*) as count").
		Group("name, status").
		Scan(&mStats)

	type SupervisorWorkload struct {
		ID       uint   `json:"id"`
		Name     string `json:"name"`
		Students int64  `json:"students"`
	}
	var workloads []SupervisorWorkload
	db.Model(&models.Assignment{}).
		Select("users.id, CONCAT(users.first_name, ' ', users.last_name) as name, count(*) as students").
		Joins("join users on users.id = assignments.supervisor_id").
		Group("users.id, users.first_name, users.last_name").
		Scan(&workloads)

	type DefenseResult struct {
		StudentID    uint    `json:"student_id"`
		StudentName  string  `json:"student_name"`
		AverageScore float64 `json:"average_score"`
		Result       string  `json:"result"`
	}
	var results []DefenseResult
	db.Model(&models.Evaluation{}).
		Select("defenses.student_id, CONCAT(users.first_name, ' ', users.last_name) as student_name, avg(evaluations.score) as average_score").
		Joins("join defenses on defenses.id = evaluations.defense_id").
		Joins("join users on users.id = defenses.student_id").
		Group("defenses.student_id, users.first_name, users.last_name").
		Scan(&results)

	for i, r := range results {
		if r.AverageScore >= 50.0 {
			results[i].Result = "Pass"
		} else {
			results[i].Result = "Fail"
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"milestones":  mStats,
		"workloads":   workloads,
		"evaluations": results,
	})
}
