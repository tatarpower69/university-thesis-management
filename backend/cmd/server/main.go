package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"university-thesis-management/backend/internal/auth"
	"university-thesis-management/backend/internal/config"
	"university-thesis-management/backend/internal/handlers"
)

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func main() {
	log.Println("Starting University Thesis Management API Server...")

	// Connect to Database
	db := config.InitDB()
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to initialize database config: %v", err)
	}
	defer sqlDB.Close()

	// Initialize Gin Engine
	r := gin.Default()

	// Enable CORS
	r.Use(corsMiddleware())

	// Serve uploaded files
	r.Static("/uploads", "./uploads")

	// Public Routes
	api := r.Group("/api")
	{
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", handlers.Register)
			authGroup.POST("/login", handlers.Login)
		}

		// Authenticated Routes
		authorized := api.Group("")
		authorized.Use(auth.AuthMiddleware())
		{
			authorized.GET("/auth/me", handlers.GetMe)
			authorized.GET("/users", handlers.GetUsers)

			// Topics
			authorized.GET("/topics", handlers.GetTopics)
			authorized.POST("/topics", handlers.CreateTopic)
			authorized.POST("/topics/:id/claim", handlers.ClaimTopic)
			authorized.POST("/topics/:id/approve", handlers.ApproveTopic) // Checked internally by role

			// Assignments
			authorized.GET("/assignments", handlers.GetAssignments)
			authorized.POST("/assignments", auth.AuthMiddleware("admin"), handlers.CreateAssignment)

			// Milestones
			authorized.GET("/students/:id/milestones", handlers.GetStudentMilestones)

			// Submissions
			authorized.POST("/submissions", auth.AuthMiddleware("student"), handlers.CreateSubmission)
			authorized.GET("/submissions", handlers.GetSubmissions)
			authorized.GET("/submissions/:id/download", handlers.DownloadSubmission)

			// Reviews
			authorized.POST("/reviews", auth.AuthMiddleware("supervisor", "reviewer"), handlers.CreateReview)
			authorized.GET("/reviews", handlers.GetReviews)

			// Defenses
			authorized.GET("/defenses", handlers.GetDefenses)
			authorized.POST("/defenses", auth.AuthMiddleware("admin"), handlers.CreateDefense)

			// Evaluations
			authorized.POST("/evaluations", auth.AuthMiddleware("reviewer", "admin", "supervisor"), handlers.CreateEvaluation)
			authorized.GET("/evaluations", handlers.GetEvaluations)

			// Reports
			authorized.GET("/reports", auth.AuthMiddleware("admin"), handlers.GetReports)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server listening on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server run failed: %v", err)
	}
}
