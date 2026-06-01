package models

import "time"

type FoodItem struct {
	ID             string    `gorm:"type:char(36);primaryKey" json:"id"`
	CategoryID     *int      `gorm:"type:int;index" json:"category_id,omitempty"`
	Name           string    `gorm:"type:varchar(100);index;not null" json:"name"`
	Barcode        string    `gorm:"type:varchar(50);uniqueIndex" json:"barcode,omitempty"`
	Brand          string    `gorm:"type:varchar(100)" json:"brand,omitempty"`
	ServingUnit    string    `gorm:"type:varchar(20);default:g" json:"serving_unit"`
	ServingSize    float64   `gorm:"type:decimal(8,1);default:100" json:"serving_size"`
	CaloriesKcal   float64   `gorm:"type:decimal(8,1)" json:"calories_kcal,omitempty"`
	ProteinG       float64   `gorm:"type:decimal(8,1)" json:"protein_g,omitempty"`
	FatG           float64   `gorm:"type:decimal(8,1)" json:"fat_g,omitempty"`
	CarbsG         float64   `gorm:"type:decimal(8,1)" json:"carbs_g,omitempty"`
	FiberG         float64   `gorm:"type:decimal(8,1)" json:"fiber_g,omitempty"`
	SugarG         float64   `gorm:"type:decimal(8,1)" json:"sugar_g,omitempty"`
	SodiumMg       float64   `gorm:"type:decimal(8,1)" json:"sodium_mg,omitempty"`
	CholesterolMg  float64   `gorm:"type:decimal(8,1)" json:"cholesterol_mg,omitempty"`
	SaturatedFatG  float64   `gorm:"type:decimal(8,1)" json:"saturated_fat_g,omitempty"`
	TransFatG      float64   `gorm:"type:decimal(8,1)" json:"trans_fat_g,omitempty"`
	VitaminAMcg    float64   `gorm:"type:decimal(8,1)" json:"vitamin_a_mcg,omitempty"`
	VitaminCMg     float64   `gorm:"type:decimal(8,1)" json:"vitamin_c_mg,omitempty"`
	VitaminDMcg    float64   `gorm:"type:decimal(8,1)" json:"vitamin_d_mcg,omitempty"`
	CalciumMg      float64   `gorm:"type:decimal(8,1)" json:"calcium_mg,omitempty"`
	IronMg         float64   `gorm:"type:decimal(8,1)" json:"iron_mg,omitempty"`
	PotassiumMg    float64   `gorm:"type:decimal(8,1)" json:"potassium_mg,omitempty"`
	PurineMg       float64   `gorm:"type:decimal(8,1)" json:"purine_mg,omitempty"`
	GlycemicIndex  int       `gorm:"type:int" json:"glycemic_index,omitempty"`
	IsVerified     bool      `gorm:"default:false" json:"is_verified"`
	ImageURL       string    `gorm:"type:varchar(255)" json:"image_url,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	// 关联
	Category *FoodCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

func (FoodItem) TableName() string {
	return "food_items"
}
