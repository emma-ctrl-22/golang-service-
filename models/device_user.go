package models

import (
	"time"
)

type DeviceUser struct {
	ID         int       `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	DeviceID   string    `json:"deviceId" db:"device_id" gorm:"not null"`
	UserID     string    `json:"userId" db:"user_id" gorm:"not null"`
	CustomName string    `json:"customName" db:"custom_name"`
	Icon       string    `json:"icon" db:"icon"`
	Role       string    `json:"role" db:"role" gorm:"default:viewer;check:role IN ('owner','admin','viewer')"`
	AddedAt    time.Time `json:"addedAt" db:"added_at" gorm:"autoCreateTime"`
}
