package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"stackwise/internal/models"
	"stackwise/internal/services"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	formService *services.FormService
}

func NewHandler() *Handler {
	return &Handler{
		formService: services.NewFormService(),
	}
}

// Admin Panel Handlers

// AdminIndex renders the admin dashboard
func (h *Handler) AdminIndex(c *gin.Context) {
	forms, err := h.formService.GetAllForms()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Failed to load forms",
		})
		return
	}

	c.HTML(http.StatusOK, "admin_index.html", gin.H{
		"forms": forms,
	})
}

// AdminCreateFormPage renders the create form page
func (h *Handler) AdminCreateFormPage(c *gin.Context) {
	c.HTML(http.StatusOK, "create_form.html", gin.H{})
}

// AdminCreateForm handles form creation
func (h *Handler) AdminCreateForm(c *gin.Context) {
	title := c.PostForm("title")
	description := c.PostForm("description")
	topXStr := c.PostForm("top_x")

	if title == "" {
		c.HTML(http.StatusBadRequest, "admin/create_form.html", gin.H{
			"error": "Title is required",
		})
		return
	}

	topX := 0
	if topXStr != "" {
		var err error
		topX, err = strconv.Atoi(topXStr)
		if err != nil || topX < 0 {
			c.HTML(http.StatusBadRequest, "admin/create_form.html", gin.H{
				"error": "Invalid Top X value",
			})
			return
		}
	}

	form, err := h.formService.CreateForm(title, description, topX)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "admin/create_form.html", gin.H{
			"error": "Failed to create form",
		})
		return
	}

	c.Redirect(http.StatusFound, "/admin/forms/"+strconv.Itoa(int(form.ID))+"/edit")
}

// AdminEditFormPage renders the edit form page
func (h *Handler) AdminEditFormPage(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"error": "Invalid form ID",
		})
		return
	}

	form, err := h.formService.GetForm(uint(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"error": "Form not found",
		})
		return
	}

	groupedChoices, err := h.formService.GetFormChoicesGrouped(uint(id))
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Failed to load choices",
		})
		return
	}

	c.HTML(http.StatusOK, "edit_form.html", gin.H{
		"form":    form,
		"choices": groupedChoices,
	})
}

// AdminUpdateForm handles form updates
func (h *Handler) AdminUpdateForm(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form ID"})
		return
	}

	title := c.PostForm("title")
	description := c.PostForm("description")
	topXStr := c.PostForm("top_x")
	activeStr := c.PostForm("active")

	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}

	topX := 0
	if topXStr != "" {
		topX, err = strconv.Atoi(topXStr)
		if err != nil || topX < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Top X value"})
			return
		}
	}

	active := activeStr == "on" || activeStr == "true"

	_, err = h.formService.UpdateForm(uint(id), title, description, topX, active)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update form"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// AdminUploadCSV handles CSV file uploads
func (h *Handler) AdminUploadCSV(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form ID"})
		return
	}

	file, err := c.FormFile("csv_file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	// Validate file type
	if !strings.HasSuffix(strings.ToLower(file.Filename), ".csv") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File must be a CSV"})
		return
	}

	err = h.formService.ProcessCSVUpload(uint(id), file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "CSV uploaded successfully"})
}

// AdminDeleteForm handles form deletion
func (h *Handler) AdminDeleteForm(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form ID"})
		return
	}

	err = h.formService.DeleteForm(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete form"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// Public Form Handlers

// FormView renders the public form for users to fill
func (h *Handler) FormView(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"error": "Invalid form ID",
		})
		return
	}

	form, err := h.formService.GetForm(uint(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"error": "Form not found",
		})
		return
	}

	if !form.Active {
		c.HTML(http.StatusForbidden, "error.html", gin.H{
			"error": "This form is not currently active",
		})
		return
	}

	groupedChoices, err := h.formService.GetFormChoicesGrouped(uint(id))
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Failed to load choices",
		})
		return
	}

	c.HTML(http.StatusOK, "form.html", gin.H{
		"form":    form,
		"choices": groupedChoices,
	})
}

// FormSubmit handles form submissions
func (h *Handler) FormSubmit(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form ID"})
		return
	}

	var submission struct {
		UserID      string                  `json:"user_id"`
		FreeText    string                  `json:"free_text"`
		Rankings    []models.ResponseChoice `json:"rankings"`
		FieldValues map[string]string       `json:"field_values"` // field_id -> value
	}

	if err := c.ShouldBindJSON(&submission); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid submission data"})
		return
	}

	// Generate user ID if not provided (using session or IP)
	if submission.UserID == "" {
		submission.UserID = c.ClientIP()
	}

	// Validate rankings
	if err := h.formService.ValidateRankings(submission.Rankings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert string field IDs to uint
	fieldValues := make(map[uint]string)
	for fieldIDStr, value := range submission.FieldValues {
		if fieldIDStr != "" {
			fieldID, err := strconv.ParseUint(fieldIDStr, 10, 32)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid field ID: " + fieldIDStr})
				return
			}
			fieldValues[uint(fieldID)] = value
		}
	}

	err = h.formService.SubmitResponseWithFields(uint(id), submission.UserID, submission.FreeText, submission.Rankings, fieldValues)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Response submitted successfully",
		"redirect": "/forms/" + idStr + "/results",
	})
}

// FormResults displays the results/stats for a form
func (h *Handler) FormResults(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"error": "Invalid form ID",
		})
		return
	}

	form, err := h.formService.GetForm(uint(id))
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"error": "Form not found",
		})
		return
	}

	stats, err := h.formService.GetFormStats(uint(id))
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Failed to load results",
		})
		return
	}

	c.HTML(http.StatusOK, "results.html", gin.H{
		"form":  form,
		"stats": stats,
	})
}

// API Handlers

// APIGetFormStats returns form statistics as JSON
func (h *Handler) APIGetFormStats(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form ID"})
		return
	}

	stats, err := h.formService.GetFormStats(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// APIGetFormChoices returns form choices as JSON
func (h *Handler) APIGetFormChoices(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form ID"})
		return
	}

	groupedChoices, err := h.formService.GetFormChoicesGrouped(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, groupedChoices)
}

// Home renders the homepage
func (h *Handler) Home(c *gin.Context) {
	forms, err := h.formService.GetAllForms()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Failed to load forms",
		})
		return
	}

	// Filter only active forms for public view
	var activeForms []models.Form
	for _, form := range forms {
		if form.Active {
			activeForms = append(activeForms, form)
		}
	}

	c.HTML(http.StatusOK, "home.html", gin.H{
		"forms": activeForms,
	})
}

// Form Field Management Handlers

// AdminCreateFormField creates a new form field
func (h *Handler) AdminCreateFormField(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form ID"})
		return
	}

	fieldType := c.PostForm("field_type")
	label := c.PostForm("label")
	placeholder := c.PostForm("placeholder")
	requiredStr := c.PostForm("required")
	orderStr := c.PostForm("order")

	if fieldType == "" || label == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Field type and label are required"})
		return
	}

	required := requiredStr == "on" || requiredStr == "true"

	order := 0
	if orderStr != "" {
		orderInt, err := strconv.Atoi(orderStr)
		if err == nil {
			order = orderInt
		}
	}

	field, err := h.formService.CreateFormField(uint(id), fieldType, label, placeholder, required, order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"field":   field,
	})
}

// AdminUpdateFormField updates an existing form field
func (h *Handler) AdminUpdateFormField(c *gin.Context) {
	idStr := c.Param("id")
	fieldIDStr := c.Param("field_id")

	_, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form ID"})
		return
	}

	fieldID, err := strconv.ParseUint(fieldIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid field ID"})
		return
	}

	fieldType := c.PostForm("field_type")
	label := c.PostForm("label")
	placeholder := c.PostForm("placeholder")
	requiredStr := c.PostForm("required")
	orderStr := c.PostForm("order")

	if fieldType == "" || label == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Field type and label are required"})
		return
	}

	required := requiredStr == "on" || requiredStr == "true"

	order := 0
	if orderStr != "" {
		orderInt, err := strconv.Atoi(orderStr)
		if err == nil {
			order = orderInt
		}
	}

	field, err := h.formService.UpdateFormField(uint(fieldID), fieldType, label, placeholder, required, order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"field":   field,
	})
}

// AdminDeleteFormField deletes a form field
func (h *Handler) AdminDeleteFormField(c *gin.Context) {
	idStr := c.Param("id")
	fieldIDStr := c.Param("field_id")

	_, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form ID"})
		return
	}

	fieldID, err := strconv.ParseUint(fieldIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid field ID"})
		return
	}

	err = h.formService.DeleteFormField(uint(fieldID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}
