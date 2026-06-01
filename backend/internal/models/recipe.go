package models

import "time"

type Recipe struct {
	ID            string    `gorm:"type:char(36);primaryKey" json:"id"`
	Name          string    `gorm:"type:varchar(100);not null" json:"name"`
	Description   string    `gorm:"type:text" json:"description,omitempty"`
	MealType      string    `gorm:"type:varchar(20)" json:"meal_type,omitempty"`
	CaloriesKcal  float64   `gorm:"type:decimal(8,1)" json:"calories_kcal,omitempty"`
	ProteinG      float64   `gorm:"type:decimal(8,1)" json:"protein_g,omitempty"`
	FatG          float64   `gorm:"type:decimal(8,1)" json:"fat_g,omitempty"`
	CarbsG        float64   `gorm:"type:decimal(8,1)" json:"carbs_g,omitempty"`
	PrepTimeMin   int       `gorm:"type:int" json:"prep_time_min,omitempty"`
	Difficulty    string    `gorm:"type:varchar(10)" json:"difficulty,omitempty"`
	ImageURL      string    `gorm:"type:varchar(255)" json:"image_url,omitempty"`
	Tags          string    `gorm:"type:json" json:"tags,omitempty"`
	IsOfficial    bool      `gorm:"default:false" json:"is_official"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Recipe) TableName() string {
	return "recipes"
}
