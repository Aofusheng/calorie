package models

import "time"

type DietGoal struct {
	ID            string    `gorm:"type:char(36);primaryKey" json:"id"`
	UserID        string    `gorm:"type:char(36);uniqueIndex;not null" json:"user_id"`
	GoalType      string    `gorm:"type:varchar(20);not null" json:"goal_type"`
	ActivityLevel string    `gorm:"type:varchar(20);default:moderate" json:"activity_level"`
	WeeklyLossKg  float64   `gorm:"type:decimal(4,2)" json:"weekly_loss_kg,omitempty"`
	DailyCalories int       `gorm:"type:int" json:"daily_calories,omitempty"`
	ProteinG      float64   `gorm:"type:decimal(6,1)" json:"protein_g,omitempty"`
	FatG          float64   `gorm:"type:decimal(6,1)" json:"fat_g,omitempty"`
	CarbsG        float64   `gorm:"type:decimal(6,1)" json:"carbs_g,omitempty"`
	ProteinRatio  float64   `gorm:"type:decimal(4,1)" json:"protein_ratio,omitempty"`
	FatRatio      float64   `gorm:"type:decimal(4,1)" json:"fat_ratio,omitempty"`
	CarbsRatio    float64   `gorm:"type:decimal(4,1)" json:"carbs_ratio,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (DietGoal) TableName() string {
	return "diet_goals"
}
