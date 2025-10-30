package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"stackwise/internal/database"
	"stackwise/internal/models"
	"stackwise/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDBForHandlers() (*gorm.DB, error) {
	// Use in-memory SQLite for testing
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to test database: %w", err)
	}

	// Run migrations
	err = db.AutoMigrate(
		&models.Form{},
		&models.Choice{},
		&models.FormField{},
		&models.Response{},
		&models.ResponseChoice{},
		&models.ResponseFieldValue{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to migrate test database: %w", err)
	}

	return db, nil
}

func createTestHandler(t *testing.T) (*Handler, *gorm.DB) {
	db, err := setupTestDBForHandlers()
	assert.NoError(t, err, "Failed to setup test database")

	// Replace the global DB instance with our test DB
	originalDB := database.DB
	database.DB = db

	// Create handler with the test DB
	handler := NewHandler()

	// Clean up after test
	t.Cleanup(func() {
		database.DB = originalDB
	})

	return handler, db
}

func TestHandler_AdminCreateForm(t *testing.T) {
	handler, _ := createTestHandler(t)

	// Create a test request
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/admin/forms/create", strings.NewReader("title=Test%20Form&description=Test%20Description&top_x=5"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Create gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Execute the handler
	handler.AdminCreateForm(c)

	// Verify response
	assert.Equal(t, http.StatusFound, w.Code)
}

func TestHandler_AdminUpdateForm(t *testing.T) {
	handler, db := createTestHandler(t)

	// Create a test form first
	form, err := services.NewFormService().CreateForm("Original Title", "Original Description", 3)
	assert.NoError(t, err)

	// Create a test request to update the form
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/admin/forms/"+strconv.Itoa(int(form.ID))+"/update", strings.NewReader("title=Updated%20Title&description=Updated%20Description&top_x=7&active=true"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Create gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{gin.Param{Key: "id", Value: strconv.Itoa(int(form.ID))}}

	// Execute the handler
	handler.AdminUpdateForm(c)

	// Verify response
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandler_AdminDeleteForm(t *testing.T) {
	handler, db := createTestHandler(t)

	// Create a test form first
	form, err := services.NewFormService().CreateForm("Test Form", "Test Description", 0)
	assert.NoError(t, err)

	// Create a test request to delete the form
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/admin/forms/"+strconv.Itoa(int(form.ID)), nil)

	// Create gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{gin.Param{Key: "id", Value: strconv.Itoa(int(form.ID))}}

	// Execute the handler
	handler.AdminDeleteForm(c)

	// Verify response
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandler_AdminUploadCSV(t *testing.T) {
	handler, db := createTestHandler(t)

	// Create a test form first
	form, err := services.NewFormService().CreateForm("Test Form", "Test Description", 0)
	assert.NoError(t, err)

	// Create a test request to upload CSV (this is a basic test since actual file handling is complex)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/admin/forms/"+strconv.Itoa(int(form.ID))+"/upload-csv", nil)
	req.Header.Set("Content-Type", "multipart/form-data")

	// Create gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{gin.Param{Key: "id", Value: strconv.Itoa(int(form.ID))}}

	// Execute the handler
	handler.AdminUploadCSV(c)

	// Verify response (should be bad request since no file is provided)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandler_FormView(t *testing.T) {
	handler, db := createTestHandler(t)

	// Create a test form first
	form, err := services.NewFormService().CreateForm("Test Form", "Test Description", 0)
	assert.NoError(t, err)

	// Create a test request to view the form
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/forms/"+strconv.Itoa(int(form.ID)), nil)

	// Create gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{gin.Param{Key: "id", Value: strconv.Itoa(int(form.ID))}}

	// Execute the handler
	handler.FormView(c)

	// Verify response (should be OK since form exists)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandler_FormSubmit(t *testing.T) {
	handler, db := createTestHandler(t)

	// Create a test form first
	form, err := services.NewFormService().CreateForm("Test Form", "Test Description", 0)
	assert.NoError(t, err)

	// Create a test request to submit form (we'll use minimal valid data)
	w := httptest.NewRecorder()
	submissionData := map[string]interface{}{
		"user_id":   "test-user",
		"free_text": "Some free text",
		"rankings": []map[string]interface{}{
			{
				"choice_id": 1,
				"rank":      1,
			},
		},
		"field_values": map[string]string{},
	}

	jsonData, _ := json.Marshal(submissionData)
	req, _ := http.NewRequest("POST", "/forms/"+strconv.Itoa(int(form.ID))+"/submit", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	// Create gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{gin.Param{Key: "id", Value: strconv.Itoa(int(form.ID))}}

	// Execute the handler
	handler.FormSubmit(c)

	// Verify response (should be success since we're not validating all fields)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandler_Home(t *testing.T) {
	handler, db := createTestHandler(t)

	// Create a test request to view the home page
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)

	// Create gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	// Execute the handler
	handler.Home(c)

	// Verify response (should be OK)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandler_AdminCreateFormField(t *testing.T) {
	handler, db := createTestHandler(t)

	// Create a test form first
	form, err := services.NewFormService().CreateForm("Test Form", "Test Description", 0)
	assert.NoError(t, err)

	// Create a test request to create form field
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/admin/forms/"+strconv.Itoa(int(form.ID))+"/fields", strings.NewReader("field_type=text&label=Email%20Field&placeholder=Enter%20your%20email&required=true"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Create gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{gin.Param{Key: "id", Value: strconv.Itoa(int(form.ID))}}

	// Execute the handler
	handler.AdminCreateFormField(c)

	// Verify response (should be OK since form exists)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandler_AdminUpdateFormField(t *testing.T) {
	handler, db := createTestHandler(t)

	// Create a test form first
	form, err := services.NewFormService().CreateForm("Test Form", "Test Description", 0)
	assert.NoError(t, err)

	// Create a test form field first
	field, err := services.NewFormService().CreateFormField(form.ID, "text", "Email Field", "Enter your email", true, 0)
	assert.NoError(t, err)

	// Create a test request to update form field
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/admin/forms/"+strconv.Itoa(int(form.ID))+"/fields/"+strconv.Itoa(int(field.ID)), strings.NewReader("field_type=email&label=Updated%20Email%20Field&placeholder=Enter%20your%20updated%20email&required=false"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Create gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{
		gin.Param{Key: "id", Value: strconv.Itoa(int(form.ID))},
		gin.Param{Key: "field_id", Value: strconv.Itoa(int(field.ID))},
	}

	// Execute the handler
	handler.AdminUpdateFormField(c)

	// Verify response (should be OK)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandler_AdminDeleteFormField(t *testing.T) {
	handler, db := createTestHandler(t)

	// Create a test form first
	form, err := services.NewFormService().CreateForm("Test Form", "Test Description", 0)
	assert.NoError(t, err)

	// Create a test form field first
	field, err := services.NewFormService().CreateFormField(form.ID, "text", "Email Field", "Enter your email", true, 0)
	assert.NoError(t, err)

	// Create a test request to delete form field
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/admin/forms/"+strconv.Itoa(int(form.ID))+"/fields/"+strconv.Itoa(int(field.ID)), nil)

	// Create gin context
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{
		gin.Param{Key: "id", Value: strconv.Itoa(int(form.ID))},
		gin.Param{Key: "field_id", Value: strconv.Itoa(int(field.ID))},
	}

	// Execute the handler
	handler.AdminDeleteFormField(c)

	// Verify response (should be OK)
	assert.Equal(t, http.StatusOK, w.Code)
}
