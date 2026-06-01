package models

import "time"

type HealthProfile struct {
	ID             string    `gorm:"type:char(36);primaryKey" json:"id"`
	UserID         string    `gorm:"type:char(36);uniqueIndex;not null" json:"user_id"`
	Nickname       string    `gorm:"type:varchar(50)" json:"nickname,omitempty"`
	Gender         string    `gorm:"type:varchar(10)" json:"gender,omitempty"`
	BirthDate      string    `gorm:"type:date" json:"birth_date,omitempty"`
	HeightCm       float64   `gorm:"type:decimal(5,1)" json:"height_cm,omitempty"`
	WeightKg       float64   `gorm:"type:decimal(5,1)" json:"weight_kg,omitempty"`
	WaistCm        float64   `gorm:"type:decimal(5,1)" json:"waist_cm,omitempty"`
	HipCm          float64   `gorm:"type:decimal(5,1)" json:"hip_cm,omitempty"`
	BodyFatPercent float64   `gorm:"type:decimal(4,1)" json:"body_fat_percent,omitempty"`
	BMR            int       `gorm:"type:int" json:"bmr,omitempty"`
	BMI            float64   `gorm:"type:decimal(4,1)" json:"bmi,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (HealthProfile) TableName() string {
	return "health_profiles"
}
