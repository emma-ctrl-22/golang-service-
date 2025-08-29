package models

import (
	"time"
)

type Coordinates struct {
	Lat float64 `json:"lat" db:"latitude"`
	Lng float64 `json:"lng" db:"longitude"`
}

type Location struct {
	DeviceID  string    `json:"deviceId" db:"device_id" gorm:"primaryKey"`
	Address   string    `json:"address" db:"address"`
	Latitude  *float64  `json:"latitude,omitempty" db:"latitude"`
	Longitude *float64  `json:"longitude,omitempty" db:"longitude"`
	CreatedAt time.Time `json:"createdAt" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at" gorm:"autoUpdateTime"`

	// Helper method to get Coordinates
	Coordinates *Coordinates `json:"coordinates,omitempty" gorm:"-"`
}

// GetCoordinates returns coordinates if both lat/lng exist
func (l *Location) GetCoordinates() *Coordinates {
	if l.Latitude != nil && l.Longitude != nil {
		return &Coordinates{
			Lat: *l.Latitude,
			Lng: *l.Longitude,
		}
	}
	return nil
}

type Device struct {
	DeviceID      string    `json:"deviceId" db:"device_id" gorm:"primaryKey"`
	OwnerID       *string   `json:"ownerId,omitempty" db:"owner_id"`
	IsNew         bool      `json:"isNew" db:"is_new" gorm:"default:true"`
	Password      string    `json:"password" db:"password" gorm:"not null"`
	CreatedAt     time.Time `json:"createdAt" db:"created_at" gorm:"autoCreateTime"`
	LastUpdated   time.Time `json:"lastUpdated" db:"last_updated" gorm:"autoUpdateTime"`
	CurrentStatus string    `json:"currentStatus" db:"current_status" gorm:"default:off;check:current_status IN ('on','off')"`
	LastSignalAt  time.Time `json:"lastSignalAt" db:"last_signal_at" gorm:"autoCreateTime"`
	Voltage       *float64  `json:"voltage,omitempty" db:"voltage"`
}
