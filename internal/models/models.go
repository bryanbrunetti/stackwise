package models

import (
	"time"

	"gorm.io/gorm"
)

// Form represents a ranking form
type Form struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title" gorm:"not null"`
	Description string         `json:"description"`
	TopX        int            `json:"top_x" gorm:"default:0"` // 0 means no limit
	Active      bool           `json:"active" gorm:"default:true"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	Choices    []Choice    `json:"choices" gorm:"foreignKey:FormID;constraint:OnDelete:CASCADE"`
	FormFields []FormField `json:"form_fields" gorm:"foreignKey:FormID;constraint:OnDelete:CASCADE"`
	Responses  []Response  `json:"responses" gorm:"foreignKey:FormID;constraint:OnDelete:CASCADE"`
}

// Choice represents a choice option in a form
type Choice struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	FormID      uint      `json:"form_id" gorm:"not null"`
	Name        string    `json:"name" gorm:"not null"`
	Group       string    `json:"group"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relationships
	Form            Form             `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	ResponseChoices []ResponseChoice `json:"-" gorm:"foreignKey:ChoiceID;constraint:OnDelete:CASCADE"`
}

// FormField represents a custom field in a form
type FormField struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	FormID      uint      `json:"form_id" gorm:"not null"`
	FieldType   string    `json:"field_type" gorm:"not null"` // "text", "textarea", "email", etc.
	Label       string    `json:"label" gorm:"not null"`
	Placeholder string    `json:"placeholder"`
	Required    bool      `json:"required" gorm:"default:false"`
	Order       int       `json:"order" gorm:"default:0"` // Display order
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relationships
	Form                Form                 `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	ResponseFieldValues []ResponseFieldValue `json:"-" gorm:"foreignKey:FormFieldID;constraint:OnDelete:CASCADE"`
}

// Response represents a user's response to a form
type Response struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	FormID    uint      `json:"form_id" gorm:"not null"`
	UserID    string    `json:"user_id"` // Could be session ID or user identifier
	FreeText  string    `json:"free_text"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	Form                Form                 `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	ResponseChoices     []ResponseChoice     `json:"response_choices" gorm:"foreignKey:ResponseID;constraint:OnDelete:CASCADE"`
	ResponseFieldValues []ResponseFieldValue `json:"response_field_values" gorm:"foreignKey:ResponseID;constraint:OnDelete:CASCADE"`
}

// ResponseFieldValue represents a user's input for a custom form field
type ResponseFieldValue struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ResponseID  uint      `json:"response_id" gorm:"not null"`
	FormFieldID uint      `json:"form_field_id" gorm:"not null"`
	Value       string    `json:"value"`
	CreatedAt   time.Time `json:"created_at"`

	// Relationships
	Response  Response  `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	FormField FormField `json:"form_field" gorm:"constraint:OnDelete:CASCADE"`
}

// ResponseChoice represents a ranked choice in a response
type ResponseChoice struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	ResponseID uint      `json:"response_id" gorm:"not null"`
	ChoiceID   uint      `json:"choice_id" gorm:"not null"`
	Rank       int       `json:"rank" gorm:"not null"` // 1 is highest rank
	CreatedAt  time.Time `json:"created_at"`

	// Relationships
	Response Response `json:"-" gorm:"constraint:OnDelete:CASCADE"`
	Choice   Choice   `json:"choice" gorm:"constraint:OnDelete:CASCADE"`
}

// ChoiceRanking represents aggregated ranking data for charts
type ChoiceRanking struct {
	ChoiceID    uint        `json:"choice_id"`
	ChoiceName  string      `json:"choice_name"`
	Group       string      `json:"group"`
	TotalVotes  int         `json:"total_votes"`
	AverageRank float64     `json:"average_rank"`
	RankCounts  map[int]int `json:"rank_counts"` // rank -> count
}

// FormStats represents statistics for a form
type FormStats struct {
	FormID         uint            `json:"form_id"`
	TotalResponses int             `json:"total_responses"`
	ChoiceStats    []ChoiceRanking `json:"choice_stats"`
}
