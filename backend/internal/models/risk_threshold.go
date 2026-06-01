package models

import "time"

type RiskThreshold struct {
	ID             string    `gorm:"type:char(36);primaryKey" json:"id"`
	NutrientName   string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"nutrient_name"`
	Unit           string    `gorm:"type:varchar(20);not null" json:"unit"`
	PerMealMax     float64   `gorm:"type:decimal(8,1)" json:"per_meal_max"`
	PerDayMax      float64   `gorm:"type:decimal(8,1)" json:"per_day_max"`
	Severity       string    `gorm:"type:varchar(20)" json:"severity"`
	WarningMessage string    `gorm:"type:text" json:"warning_message"`
	Suggestion     string    `gorm:"type:text" json:"suggestion"`
	IsActive       bool      `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (RiskThreshold) TableName() string {
	return "risk_thresholds"
}
