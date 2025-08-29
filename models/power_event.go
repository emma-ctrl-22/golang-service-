package models

import (
	"time"
)

type PowerEvent struct {
	ID              int       `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	DeviceID        string    `json:"deviceId" db:"device_id" gorm:"not null"`
	EventType       string    `json:"eventType" db:"event_type" gorm:"check:event_type IN ('on','off','outage_start','outage_end')"`
	Timestamp       time.Time `json:"timestamp" db:"timestamp" gorm:"autoCreateTime"`
	Voltage         *float64  `json:"voltage,omitempty" db:"voltage"`
	DurationMinutes *float64  `json:"durationMinutes,omitempty" db:"duration_minutes"`
}
