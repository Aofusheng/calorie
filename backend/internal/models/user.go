package models

import (
	"time"
)

// User 用户表
type User struct {
	ID           string    `gorm:"type:char(36);primaryKey" json:"id"`
	Username     string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"`
	Email        *string   `gorm:"type:varchar(100);uniqueIndex" json:"email,omitempty"`
	Phone        string    `gorm:"type:varchar(20)" json:"phone,omitempty"`
	Role         string    `gorm:"type:varchar(20);default:user" json:"role"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// 关联
	HealthProfile    *HealthProfile     `gorm:"foreignKey:UserID" json:"health_profile,omitempty"`
	DietGoal         *DietGoal          `gorm:"foreignKey:UserID" json:"diet_goal,omitempty"`
	HealthTags       []HealthTag        `gorm:"foreignKey:UserID" json:"health_tags,omitempty"`
	DietRecords      []DietRecord       `gorm:"foreignKey:UserID" json:"diet_records,omitempty"`
	AlertRecords     []AlertRecord      `gorm:"foreignKey:UserID" json:"alert_records,omitempty"`
	UserRecommendations []UserRecommendation `gorm:"foreignKey:UserID" json:"recommendations,omitempty"`
}

func (User) TableName() string {
	return "users"
}
