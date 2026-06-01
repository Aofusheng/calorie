package models

import "time"

type FoodCategory struct {
	ID        int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"type:varchar(50);not null" json:"name"`
	ParentID  *int      `gorm:"type:int;index" json:"parent_id"`
	Icon      string    `gorm:"type:varchar(100)" json:"icon,omitempty"`
	SortOrder int       `gorm:"type:int;default:0" json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	Children  []FoodCategory `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

func (FoodCategory) TableName() string {
	return "food_categories"
}
