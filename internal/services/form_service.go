package services

import (
	"encoding/csv"
	"fmt"
	"mime/multipart"
	"stackwise/internal/database"
	"stackwise/internal/models"
	"strings"
)

type FormService struct{}

func NewFormService() *FormService {
	return &FormService{}
}

// CreateForm creates a new form
func (s *FormService) CreateForm(title, description string, topX int) (*models.Form, error) {
	form := &models.Form{
		Title:       title,
		Description: description,
		TopX:        topX,
		Active:      true,
	}

	if err := database.DB.Create(form).Error; err != nil {
		return nil, fmt.Errorf("failed to create form: %w", err)
	}

	return form, nil
}

// GetForm retrieves a form by ID with its choices and form fields
func (s *FormService) GetForm(id uint) (*models.Form, error) {
	var form models.Form
	if err := database.DB.Preload("Choices").First(&form, id).Error; err != nil {
		return nil, fmt.Errorf("failed to get form: %w", err)
	}

	// Load form fields separately to avoid query issues
	if err := database.DB.Where("form_id = ?", id).Order("\"order\", id").Find(&form.FormFields).Error; err != nil {
		// Don't fail if form fields can't be loaded, just log and continue
		fmt.Printf("Warning: failed to load form fields: %v\n", err)
	}

	return &form, nil
}

// GetAllForms retrieves all forms
func (s *FormService) GetAllForms() ([]models.Form, error) {
	var forms []models.Form
	if err := database.DB.Preload("Choices").Find(&forms).Error; err != nil {
		return nil, fmt.Errorf("failed to get forms: %w", err)
	}

	// Load form fields for each form separately
	for i := range forms {
		database.DB.Where("form_id = ?", forms[i].ID).Order("\"order\", id").Find(&forms[i].FormFields)
	}

	return forms, nil
}

// UpdateForm updates an existing form
func (s *FormService) UpdateForm(id uint, title, description string, topX int, active bool) (*models.Form, error) {
	var form models.Form
	if err := database.DB.First(&form, id).Error; err != nil {
		return nil, fmt.Errorf("form not found: %w", err)
	}

	form.Title = title
	form.Description = description
	form.TopX = topX
	form.Active = active

	if err := database.DB.Save(&form).Error; err != nil {
		return nil, fmt.Errorf("failed to update form: %w", err)
	}

	return &form, nil
}

// DeleteForm deletes a form
func (s *FormService) DeleteForm(id uint) error {
	if err := database.DB.Delete(&models.Form{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete form: %w", err)
	}

	return nil
}

// ProcessCSVUpload processes uploaded CSV file and creates choices
func (s *FormService) ProcessCSVUpload(formID uint, file *multipart.FileHeader) error {
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	reader := csv.NewReader(src)
	reader.TrimLeadingSpace = true

	// Skip header row if exists
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) == 0 {
		return fmt.Errorf("CSV file is empty")
	}

	// Clear existing choices for this form
	if err := database.DB.Where("form_id = ?", formID).Delete(&models.Choice{}).Error; err != nil {
		return fmt.Errorf("failed to clear existing choices: %w", err)
	}

	var choices []models.Choice
	for i, record := range records {
		// Skip header row if it looks like headers
		if i == 0 && s.isHeaderRow(record) {
			continue
		}

		if len(record) < 1 {
			continue // Skip empty rows
		}

		choice := models.Choice{
			FormID: formID,
			Name:   strings.TrimSpace(record[0]),
		}

		if len(record) > 1 {
			choice.Group = strings.TrimSpace(record[1])
		}

		if len(record) > 2 {
			choice.Description = strings.TrimSpace(record[2])
		}

		if choice.Name != "" {
			choices = append(choices, choice)
		}
	}

	if len(choices) == 0 {
		return fmt.Errorf("no valid choices found in CSV")
	}

	if err := database.DB.Create(&choices).Error; err != nil {
		return fmt.Errorf("failed to create choices: %w", err)
	}

	return nil
}

// isHeaderRow checks if the first row appears to be headers
func (s *FormService) isHeaderRow(record []string) bool {
	if len(record) == 0 {
		return false
	}

	firstCell := strings.ToLower(strings.TrimSpace(record[0]))
	headerKeywords := []string{"choice", "name", "option", "item", "title"}

	for _, keyword := range headerKeywords {
		if strings.Contains(firstCell, keyword) {
			return true
		}
	}

	return false
}

// GetFormChoicesGrouped returns choices grouped by their group field
func (s *FormService) GetFormChoicesGrouped(formID uint) (map[string][]models.Choice, error) {
	var choices []models.Choice
	if err := database.DB.Where("form_id = ?", formID).Find(&choices).Error; err != nil {
		return nil, fmt.Errorf("failed to get choices: %w", err)
	}

	grouped := make(map[string][]models.Choice)
	for _, choice := range choices {
		group := choice.Group
		if group == "" {
			group = "Default"
		}
		grouped[group] = append(grouped[group], choice)
	}

	return grouped, nil
}

// SubmitResponseWithFields submits a user's response to a form with custom field values
func (s *FormService) SubmitResponseWithFields(formID uint, userID, freeText string, rankings []models.ResponseChoice, fieldValues map[uint]string) error {
	// Validate form exists and is active
	var form models.Form
	if err := database.DB.Preload("FormFields").First(&form, formID).Error; err != nil {
		return fmt.Errorf("form not found: %w", err)
	}

	if !form.Active {
		return fmt.Errorf("form is not active")
	}

	// Validate rankings count if TopX is set
	if form.TopX > 0 && len(rankings) > form.TopX {
		return fmt.Errorf("too many choices ranked (max: %d)", form.TopX)
	}

	// Validate required form fields
	for _, field := range form.FormFields {
		if field.Required {
			value, exists := fieldValues[field.ID]
			if !exists || strings.TrimSpace(value) == "" {
				return fmt.Errorf("required field '%s' is missing or empty", field.Label)
			}
		}
	}

	// Start transaction
	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create response
	response := &models.Response{
		FormID:   formID,
		UserID:   userID,
		FreeText: freeText,
	}

	if err := tx.Create(response).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to create response: %w", err)
	}

	// Create response choices
	for _, ranking := range rankings {
		ranking.ResponseID = response.ID
		if err := tx.Create(&ranking).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to create response choice: %w", err)
		}
	}

	// Create response field values
	for fieldID, value := range fieldValues {
		if strings.TrimSpace(value) != "" { // Only save non-empty values
			responseFieldValue := &models.ResponseFieldValue{
				ResponseID:  response.ID,
				FormFieldID: fieldID,
				Value:       strings.TrimSpace(value),
			}
			if err := tx.Create(responseFieldValue).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to create response field value: %w", err)
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// SubmitResponse submits a user's response to a form (backward compatible)
func (s *FormService) SubmitResponse(formID uint, userID, freeText string, rankings []models.ResponseChoice) error {
	return s.SubmitResponseWithFields(formID, userID, freeText, rankings, make(map[uint]string))
}

// GetFormStats returns statistics for a form
func (s *FormService) GetFormStats(formID uint) (*models.FormStats, error) {
	var form models.Form
	if err := database.DB.First(&form, formID).Error; err != nil {
		return nil, fmt.Errorf("form not found: %w", err)
	}

	// Get total responses count
	var totalResponses int64
	if err := database.DB.Model(&models.Response{}).Where("form_id = ?", formID).Count(&totalResponses).Error; err != nil {
		return nil, fmt.Errorf("failed to count responses: %w", err)
	}

	// Get choice statistics
	var choiceStats []models.ChoiceRanking
	var choices []models.Choice
	if err := database.DB.Where("form_id = ?", formID).Find(&choices).Error; err != nil {
		return nil, fmt.Errorf("failed to get choices: %w", err)
	}

	for _, choice := range choices {
		var responseChoices []models.ResponseChoice
		if err := database.DB.Where("choice_id = ?", choice.ID).Find(&responseChoices).Error; err != nil {
			continue
		}

		ranking := models.ChoiceRanking{
			ChoiceID:   choice.ID,
			ChoiceName: choice.Name,
			Group:      choice.Group,
			TotalVotes: len(responseChoices),
			RankCounts: make(map[int]int),
		}

		if len(responseChoices) > 0 {
			var totalRank int
			for _, rc := range responseChoices {
				totalRank += rc.Rank
				ranking.RankCounts[rc.Rank]++
			}
			ranking.AverageRank = float64(totalRank) / float64(len(responseChoices))
		}

		choiceStats = append(choiceStats, ranking)
	}

	return &models.FormStats{
		FormID:         formID,
		TotalResponses: int(totalResponses),
		ChoiceStats:    choiceStats,
	}, nil
}

// ValidateRankings validates that rankings are properly formatted
func (s *FormService) ValidateRankings(rankings []models.ResponseChoice) error {
	if len(rankings) == 0 {
		return fmt.Errorf("no rankings provided")
	}

	// Check for duplicate ranks
	rankSeen := make(map[int]bool)
	for _, ranking := range rankings {
		if ranking.Rank < 1 {
			return fmt.Errorf("rank must be positive")
		}
		if rankSeen[ranking.Rank] {
			return fmt.Errorf("duplicate rank: %d", ranking.Rank)
		}
		rankSeen[ranking.Rank] = true
	}

	return nil
}

// CreateFormField creates a new form field
func (s *FormService) CreateFormField(formID uint, fieldType, label, placeholder string, required bool, order int) (*models.FormField, error) {
	field := &models.FormField{
		FormID:      formID,
		FieldType:   fieldType,
		Label:       label,
		Placeholder: placeholder,
		Required:    required,
		Order:       order,
	}

	if err := database.DB.Create(field).Error; err != nil {
		return nil, fmt.Errorf("failed to create form field: %w", err)
	}

	return field, nil
}

// UpdateFormField updates an existing form field
func (s *FormService) UpdateFormField(fieldID uint, fieldType, label, placeholder string, required bool, order int) (*models.FormField, error) {
	var field models.FormField
	if err := database.DB.First(&field, fieldID).Error; err != nil {
		return nil, fmt.Errorf("form field not found: %w", err)
	}

	field.FieldType = fieldType
	field.Label = label
	field.Placeholder = placeholder
	field.Required = required
	field.Order = order

	if err := database.DB.Save(&field).Error; err != nil {
		return nil, fmt.Errorf("failed to update form field: %w", err)
	}

	return &field, nil
}

// DeleteFormField deletes a form field
func (s *FormService) DeleteFormField(fieldID uint) error {
	if err := database.DB.Delete(&models.FormField{}, fieldID).Error; err != nil {
		return fmt.Errorf("failed to delete form field: %w", err)
	}

	return nil
}

// GetFormFields retrieves all form fields for a form
func (s *FormService) GetFormFields(formID uint) ([]models.FormField, error) {
	var fields []models.FormField
	if err := database.DB.Where("form_id = ?", formID).Order("\"order\", id").Find(&fields).Error; err != nil {
		return nil, fmt.Errorf("failed to get form fields: %w", err)
	}

	return fields, nil
}
