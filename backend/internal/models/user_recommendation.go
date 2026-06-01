package models

import "time"

type UserRecommendation struct {
	ID            string    `gorm:"type:char(36);primaryKey" json:"id"`
	UserID        string    `gorm:"type:char(36);index;not null" json:"user_id"`
	RecommendType string    `gorm:"type:varchar(20);not null" json:"recommend_type"`
	RecommendDate string    `gorm:"type:date;not null" json:"recommend_date"`
	Content       string    `gorm:"type:json;not null" json:"content"`
	IsAccepted    *bool     `gorm:"type:tinyint(1)" json:"is_accepted,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

func (UserRecommendation) TableName() string {
	return "user_recommendations"
}
