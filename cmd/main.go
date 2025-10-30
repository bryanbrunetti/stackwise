package main

import (
	"html/template"
	"log"
	"net/http"
	"os"

	"stackwise/internal/database"
	"stackwise/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Connect to database
	config := database.LoadConfig()
	if err := database.Connect(config); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run migrations
	if err := database.Migrate(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize Gin router
	router := gin.Default()

	// Create template functions
	funcMap := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"mul": func(a, b int) int {
			return a * b
		},
		"div": func(a, b int) int {
			if b == 0 {
				return 0
			}
			return a / b
		},
		"float64": func(i int) float64 {
			return float64(i)
		},
		"intRange": func(n int) []int {
			result := make([]int, n)
			for i := 0; i < n; i++ {
				result[i] = i
			}
			return result
		},
	}

	// Load HTML templates with functions - use simple glob pattern
	router.SetFuncMap(funcMap)

	// Debug: Log template loading
	log.Println("Loading templates...")

	// Load templates explicitly to ensure they're all found
	router.LoadHTMLFiles(
		"web/templates/form.html",
		"web/templates/home.html",
		"web/templates/error.html",
		"web/templates/results.html",
		"web/templates/admin/admin_index.html",
		"web/templates/admin/create_form.html",
		"web/templates/admin/edit_form.html",
	)
	log.Println("All templates loaded")

	// Serve static files
	router.Static("/static", "./web/static")

	// Initialize handlers
	h := handlers.NewHandler()

	// Public routes
	router.GET("/", h.Home)
	router.GET("/forms/:id", h.FormView)
	router.POST("/forms/:id/submit", h.FormSubmit)
	router.GET("/forms/:id/results", h.FormResults)

	// Admin routes
	admin := router.Group("/admin")
	{
		admin.GET("/", h.AdminIndex)
		admin.GET("/forms/create", h.AdminCreateFormPage)
		admin.POST("/forms/create", h.AdminCreateForm)
		admin.GET("/forms/:id/edit", h.AdminEditFormPage)
		admin.POST("/forms/:id/update", h.AdminUpdateForm)
		admin.POST("/forms/:id/upload-csv", h.AdminUploadCSV)
		admin.DELETE("/forms/:id", h.AdminDeleteForm)

		// Form field management routes
		admin.POST("/forms/:id/fields", h.AdminCreateFormField)
		admin.PUT("/forms/:id/fields/:field_id", h.AdminUpdateFormField)
		admin.DELETE("/forms/:id/fields/:field_id", h.AdminDeleteFormField)
	}

	// API routes
	api := router.Group("/api")
	{
		api.GET("/forms/:id/stats", h.APIGetFormStats)
		api.GET("/forms/:id/choices", h.APIGetFormChoices)
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "stackwise",
		})
	})

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting Stackwise server on port %s", port)
	log.Printf("Admin panel: http://localhost:%s/admin", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
