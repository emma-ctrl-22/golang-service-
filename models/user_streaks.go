package models

import (
	"time"
)

type UserStreak struct {
	ID            int       `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	UserID        string    `json:"userId" db:"user_id" gorm:"not null"`
	DeviceID      string    `json:"deviceId" db:"device_id" gorm:"not null"`
	StreakType    string    `json:"streakType" db:"streak_type" gorm:"not null"` // e.g. 'stability', 'survival', 'outage_duration'
	CurrentLength int       `json:"currentLength" db:"current_length" gorm:"default:0"`
	LongestLength int       `json:"longestLength" db:"longest_length" gorm:"default:0"`
	LastUpdated   time.Time `json:"lastUpdated" db:"last_updated" gorm:"autoUpdateTime"`
	StartedAt     time.Time `json:"startedAt" db:"started_at" gorm:"autoCreateTime"`
}
