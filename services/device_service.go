package services

import (
	"gridguard-api/database"
	"gridguard-api/models"
	"log"
	"time"

	"gorm.io/gorm"
)

type LogDeviceVoltageInput struct {
	DeviceID string  `json:"device_id"`
	Voltage  float64 `json:"voltage"`
}

func LogDeviceVoltage(input LogDeviceVoltageInput) {
	log.Printf("DeviceID: %s, Voltage: %f", input.DeviceID, input.Voltage)
}

// GetOrCreateDevice fetches a device by ID, creates it if missing, and returns the device and previous status.
func GetOrCreateDevice(deviceID string) (models.Device, string, error) {
	var device models.Device
	prevStatus := "off"

	// Try to find existing device
	result := database.DB.First(&device, "device_id = ?", deviceID)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// Create new device
			log.Printf("Device %s not found, creating new.", deviceID)
			device = models.Device{
				DeviceID:      deviceID,
				IsNew:         true,
				CreatedAt:     time.Now(),
				LastUpdated:   time.Now(),
				LastSignalAt:  time.Now(),
				CurrentStatus: "off",
			}

			// Create device and its location in a transaction
			err := database.DB.Transaction(func(tx *gorm.DB) error {
				if err := tx.Create(&device).Error; err != nil {
					return err
				}

				// Create empty location record
				location := models.Location{
					DeviceID:  deviceID,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
				return tx.Create(&location).Error
			})

			return device, prevStatus, err
		}
		return device, prevStatus, result.Error
	}

	prevStatus = device.CurrentStatus
	return device, prevStatus, nil
}

// UpdateDeviceTimestampsAndVoltage updates timestamps, voltage, and status.
func UpdateDeviceTimestampsAndVoltage(deviceID string, voltage float64, status string) error {
	updates := map[string]interface{}{
		"last_signal_at": time.Now(),
		"last_updated":   time.Now(),
		"voltage":        voltage,
		"current_status": status,
	}

	result := database.DB.Model(&models.Device{}).
		Where("device_id = ?", deviceID).
		Updates(updates)

	return result.Error
}

// GetDeviceWithRelations fetches a device with all its related data
func GetDeviceWithRelations(deviceID string) (models.Device, error) {
	var device models.Device

	result := database.DB.Preload("Owner").
		Preload("Location").
		Preload("DeviceUsers").
		Preload("DeviceUsers.User").
		First(&device, "device_id = ?", deviceID)

	return device, result.Error
}

// GetUserDevices fetches all devices for a user
func GetUserDevices(userID string) ([]models.Device, error) {
	var devices []models.Device

	result := database.DB.Preload("Location").
		Preload("DeviceUsers", "user_id = ?", userID).
		Joins("JOIN device_users ON devices.device_id = device_users.device_id").
		Where("device_users.user_id = ?", userID).
		Find(&devices)

	return devices, result.Error
}
