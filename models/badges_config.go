package models

import (
	"time"
)

type BadgesConfig struct {
	ID          int       `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	Code        string    `json:"code" db:"code" gorm:"uniqueIndex;not null"`
	Name        string    `json:"name" db:"name" gorm:"not null"`
	Description string    `json:"description" db:"description"`
	ShareText   string    `json:"shareText" db:"share_text"`
	ImageURL    string    `json:"imageUrl" db:"image_url"`
	Type        string    `json:"type" db:"type"`
	Params      string    `json:"params" db:"params" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at" gorm:"autoUpdateTime"`
}
