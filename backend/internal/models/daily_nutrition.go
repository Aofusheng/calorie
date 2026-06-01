package models

import "time"

type DailyNutritionSummary struct {
	ID            string    `gorm:"type:char(36);primaryKey" json:"id"`
	UserID        string    `gorm:"type:char(36);uniqueIndex:idx_user_date;not null" json:"user_id"`
	RecordDate    string    `gorm:"type:date;uniqueIndex:idx_user_date;not null" json:"record_date"`
	TotalCalories float64   `gorm:"type:decimal(8,1);default:0" json:"total_calories"`
	TotalProtein  float64   `gorm:"type:decimal(8,1);default:0" json:"total_protein"`
	TotalFat      float64   `gorm:"type:decimal(8,1);default:0" json:"total_fat"`
	TotalCarbs    float64   `gorm:"type:decimal(8,1);default:0" json:"total_carbs"`
	TotalFiber    float64   `gorm:"type:decimal(8,1);default:0" json:"total_fiber"`
	TotalSugar    float64   `gorm:"type:decimal(8,1);default:0" json:"total_sugar"`
	TotalSodium   float64   `gorm:"type:decimal(8,1);default:0" json:"total_sodium"`
	TotalCalcium  float64   `gorm:"type:decimal(8,1);default:0" json:"total_calcium"`
	TotalIron     float64   `gorm:"type:decimal(8,1);default:0" json:"total_iron"`
	TotalVitaminA float64   `gorm:"type:decimal(8,1);default:0" json:"total_vitamin_a"`
	TotalVitaminC float64   `gorm:"type:decimal(8,1);default:0" json:"total_vitamin_c"`
	TotalPurine   float64   `gorm:"type:decimal(8,1);default:0" json:"total_purine"`
	DietScore     int       `gorm:"type:int" json:"diet_score,omitempty"`
	ScoreComment  string    `gorm:"type:text" json:"score_comment,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (DailyNutritionSummary) TableName() string {
	return "daily_nutrition_summary"
}
