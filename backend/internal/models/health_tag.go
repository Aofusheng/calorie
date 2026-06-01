package models

import "time"

type HealthTag struct {
	ID        string    `gorm:"type:char(36);primaryKey" json:"id"`
	UserID    string    `gorm:"type:char(36);index;not null" json:"user_id"`
	TagType   string    `gorm:"type:varchar(20);not null" json:"tag_type"`
	TagName   string    `gorm:"type:varchar(50);not null" json:"tag_name"`
	TagValue  string    `gorm:"type:varchar(100)" json:"tag_value,omitempty"`
	Severity  string    `gorm:"type:varchar(20)" json:"severity,omitempty"`
	Notes     string    `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (HealthTag) TableName() string {
	return "health_tags"
}
