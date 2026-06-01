package models

import "time"

type AlertRecord struct {
	ID             string    `gorm:"type:char(36);primaryKey" json:"id"`
	UserID         string    `gorm:"type:char(36);index;not null" json:"user_id"`
	AlertType      string    `gorm:"type:varchar(50);not null" json:"alert_type"`
	Severity       string    `gorm:"type:varchar(20)" json:"severity"`
	NutrientName   string    `gorm:"type:varchar(50);not null" json:"nutrient_name"`
	CurrentValue   float64   `gorm:"type:decimal(8,1);not null" json:"current_value"`
	ThresholdValue float64   `gorm:"type:decimal(8,1);not null" json:"threshold_value"`
	MealType       string    `gorm:"type:varchar(20)" json:"meal_type,omitempty"`
	RecordDate     string    `gorm:"type:date;not null" json:"record_date"`
	Message        string    `gorm:"type:text;not null" json:"message"`
	Suggestion     string    `gorm:"type:text" json:"suggestion,omitempty"`
	IsRead         bool      `gorm:"default:false" json:"is_read"`
	CreatedAt      time.Time `json:"created_at"`
}

func (AlertRecord) TableName() string {
	return "alert_records"
}
