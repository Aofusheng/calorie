package models

import "time"

type CommonMealFood struct {
	ID          string    `gorm:"type:char(36);primaryKey" json:"id"`
	FoodItemID  string    `gorm:"type:char(36);index;not null" json:"food_item_id"`
	CategoryID  int       `gorm:"type:int;index" json:"category_id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	ServingUnit string    `gorm:"type:varchar(20);default:g" json:"serving_unit"`
	ServingSize float64   `gorm:"type:decimal(8,1);default:100" json:"serving_size"`
	CaloriesKcal float64  `gorm:"type:decimal(8,1)" json:"calories_kcal"`
	ProteinG    float64   `gorm:"type:decimal(8,1)" json:"protein_g"`
	FatG        float64   `gorm:"type:decimal(8,1)" json:"fat_g"`
	CarbsG      float64   `gorm:"type:decimal(8,1)" json:"carbs_g"`
	FiberG      float64   `gorm:"type:decimal(8,1)" json:"fiber_g"`
	SodiumMg    float64   `gorm:"type:decimal(8,1)" json:"sodium_mg"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func (CommonMealFood) TableName() string {
	return "common_meal_foods"
}
