package services

import (
	"gridguard-api/database"
	"gridguard-api/models"
	"time"
)

// LogPowerEvent creates a new PowerEvent when status changes.
func LogPowerEvent(deviceID, status string, voltage float64) error {
	eventType := "outage_start"
	if status == "on" {
		eventType = "outage_end"
	}

	powerEvent := models.PowerEvent{
		DeviceID:  deviceID,
		EventType: eventType,
		Timestamp: time.Now(),
		Voltage:   &voltage,
	}

	result := database.DB.Create(&powerEvent)
	return result.Error
}

// GetDevicePowerEvents fetches power events for a device with pagination
func GetDevicePowerEvents(deviceID string, limit, offset int) ([]models.PowerEvent, error) {
	var events []models.PowerEvent

	result := database.DB.Where("device_id = ?", deviceID).
		Order("timestamp DESC").
		Limit(limit).
		Offset(offset).
		Find(&events)

	return events, result.Error
}

// GetRecentPowerEvents fetches recent power events across all devices
func GetRecentPowerEvents(limit int) ([]models.PowerEvent, error) {
	var events []models.PowerEvent

	result := database.DB.Preload("Device").
		Order("timestamp DESC").
		Limit(limit).
		Find(&events)

	return events, result.Error
}
