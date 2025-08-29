package models

import (
	"time"
)

type Notification struct {
	ID        int       `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	UserID    string    `json:"userId" db:"user_id" gorm:"not null"`
	Title     string    `json:"title" db:"title" gorm:"not null"`
	Body      string    `json:"body" db:"body" gorm:"not null"`
	IsRead    bool      `json:"isRead" db:"is_read" gorm:"default:false"`
	Timestamp time.Time `json:"timestamp" db:"timestamp" gorm:"autoCreateTime"`
}
