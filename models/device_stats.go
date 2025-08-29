package models

import (
	"time"
)

// Flattened stats - no longer nested
type DeviceStats struct {
	ID                        int       `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	DeviceID                  string    `json:"deviceId" db:"device_id" gorm:"not null"`
	Period                    string    `json:"period" db:"period" gorm:"check:period IN ('daily','weekly','monthly','yearly')"`
	Date                      string    `json:"date" db:"date" gorm:"type:date"`
	TotalOutageMinutes        int       `json:"totalOutageMinutes" db:"total_outage_minutes" gorm:"default:0"`
	TotalOutages              int       `json:"totalOutages" db:"total_outages" gorm:"default:0"`
	LongestOutageMinutes      int       `json:"longestOutageMinutes" db:"longest_outage_minutes" gorm:"default:0"`
	AverageRestorationMinutes int       `json:"averageRestorationMinutes" db:"average_restoration_minutes" gorm:"default:0"`
	OnTimeMinutes             int       `json:"onTimeMinutes" db:"on_time_minutes" gorm:"default:0"`
	OffTimeMinutes            int       `json:"offTimeMinutes" db:"off_time_minutes" gorm:"default:0"`
	LastUpdated               time.Time `json:"lastUpdated" db:"last_updated" gorm:"autoUpdateTime"`
} // Legacy Stats struct for backward compatibility
type Stats struct {
	TotalOutageMinutes        int `json:"totalOutageMinutes"`
	TotalOutages              int `json:"totalOutages"`
	LongestOutageMinutes      int `json:"longestOutageMinutes"`
	AverageRestorationMinutes int `json:"averageRestorationMinutes"`
	OnTimeMinutes             int `json:"onTimeMinutes"`
	OffTimeMinutes            int `json:"offTimeMinutes"`
}

// GetStats returns the stats in the legacy format
func (ds *DeviceStats) GetStats() Stats {
	return Stats{
		TotalOutageMinutes:        ds.TotalOutageMinutes,
		TotalOutages:              ds.TotalOutages,
		LongestOutageMinutes:      ds.LongestOutageMinutes,
		AverageRestorationMinutes: ds.AverageRestorationMinutes,
		OnTimeMinutes:             ds.OnTimeMinutes,
		OffTimeMinutes:            ds.OffTimeMinutes,
	}
}
