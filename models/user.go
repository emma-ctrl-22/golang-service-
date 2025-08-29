package models

import (
	"time"
)

type User struct {
	UID         string    `json:"uid" db:"uid" gorm:"primaryKey"`
	Email       string    `json:"email" db:"email" gorm:"uniqueIndex;not null"`
	DisplayName string    `json:"displayName" db:"display_name"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at" gorm:"autoUpdateTime"`
}

type Preferences struct {
	UserID               string    `json:"userId" db:"user_id" gorm:"primaryKey"`
	NotificationsEnabled bool      `json:"notificationsEnabled" db:"notifications_enabled" gorm:"default:true"`
	CreatedAt            time.Time `json:"createdAt" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"updatedAt" db:"updated_at" gorm:"autoUpdateTime"`
}

type PushToken struct {
	ID        int       `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	UserID    string    `json:"userId" db:"user_id" gorm:"not null"`
	Token     string    `json:"token" db:"token" gorm:"not null"`
	CreatedAt time.Time `json:"createdAt" db:"created_at" gorm:"autoCreateTime"`
}
