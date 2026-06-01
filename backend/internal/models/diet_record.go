package models

import "time"

// DietRecord 饮食记录主表
type DietRecord struct {
	ID          string    `gorm:"type:char(36);primaryKey" json:"id"`
	UserID      string    `gorm:"type:char(36);index;not null" json:"user_id"`
	RecordDate  string    `gorm:"type:date;not null" json:"record_date"`
	MealType    string    `gorm:"type:varchar(20);not null" json:"meal_type"`
	RecordTime  string    `gorm:"type:time" json:"record_time,omitempty"`
	InputMethod string    `gorm:"type:varchar(20)" json:"input_method,omitempty"`
	SourceImage string    `gorm:"type:varchar(255)" json:"source_image,omitempty"`
	VoiceText   string    `gorm:"type:text" json:"voice_text,omitempty"`
	Notes       string    `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// 关联
	Items []DietRecordItem `gorm:"foreignKey:RecordID" json:"items,omitempty"`
}

func (DietRecord) TableName() string {
	return "diet_records"
}

// DietRecordItem 饮食记录明细表
type DietRecordItem struct {
	ID            string    `gorm:"type:char(36);primaryKey" json:"id"`
	RecordID      string    `gorm:"type:char(36);index;not null" json:"record_id"`
	FoodItemID    string    `gorm:"type:char(36);not null" json:"food_item_id"`
	FoodName      string    `gorm:"type:varchar(100);not null" json:"food_name"`
	Quantity      float64   `gorm:"type:decimal(8,1);not null;default:1" json:"quantity"`
	Unit          string    `gorm:"type:varchar(20);default:份" json:"unit"`
	ServingWeight float64   `gorm:"type:decimal(8,1)" json:"serving_weight,omitempty"`
	CaloriesKcal  float64   `gorm:"type:decimal(8,1)" json:"calories_kcal,omitempty"`
	ProteinG      float64   `gorm:"type:decimal(8,1)" json:"protein_g,omitempty"`
	FatG          float64   `gorm:"type:decimal(8,1)" json:"fat_g,omitempty"`
	CarbsG        float64   `gorm:"type:decimal(8,1)" json:"carbs_g,omitempty"`
	FiberG        float64   `gorm:"type:decimal(8,1)" json:"fiber_g,omitempty"`
	SugarG        float64   `gorm:"type:decimal(8,1)" json:"sugar_g,omitempty"`
	SodiumMg      float64   `gorm:"type:decimal(8,1)" json:"sodium_mg,omitempty"`
	Confidence    float64   `gorm:"type:decimal(3,2)" json:"confidence,omitempty"`
	IsCorrected   bool      `gorm:"default:false" json:"is_corrected"`
	CreatedAt     time.Time `json:"created_at"`

	// 关联
	FoodItem *FoodItem `gorm:"foreignKey:FoodItemID" json:"food_item,omitempty"`
}

func (DietRecordItem) TableName() string {
	return "diet_record_items"
}
