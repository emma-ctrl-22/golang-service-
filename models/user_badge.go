package models

import (
	"time"
)

// Flattened badge metadata - no longer nested
type UserBadge struct {
	ID             int       `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	UserID         string    `json:"userId" db:"user_id" gorm:"not null"`
	DeviceID       string    `json:"deviceId" db:"device_id"`
	BadgeCode      string    `json:"badgeCode" db:"badge_code" gorm:"not null"`
	EarnedAt       time.Time `json:"earnedAt" db:"earned_at" gorm:"autoCreateTime"`
	MetadataValue  *float64  `json:"metadataValue,omitempty" db:"metadata_value"`
	MetadataStreak *int      `json:"metadataStreak,omitempty" db:"metadata_streak"`
} // Legacy BadgeMetadata struct for backward compatibility
type BadgeMetadata struct {
	Value  *float64 `json:"value,omitempty"`
	Streak *int     `json:"streak,omitempty"`
}

// GetMetadata returns the metadata in the legacy format
func (ub *UserBadge) GetMetadata() BadgeMetadata {
	return BadgeMetadata{
		Value:  ub.MetadataValue,
		Streak: ub.MetadataStreak,
	}
}
