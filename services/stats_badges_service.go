package services

import (
	"encoding/json"
	"fmt"
	"gridguard-api/database"
	"gridguard-api/models"
	"log"
	"time"
)

// UpdateStatsAndBadges runs background stats and badge updates.
func UpdateStatsAndBadges(deviceID, status string) {
	log.Printf("[Background] Updating stats and badges for device %s, status %s", deviceID, status)

	// Update daily stats
	if err := updateDailyStats(deviceID, status); err != nil {
		log.Printf("[Background] Failed to update daily stats: %v", err)
	}

	// Check and award badges
	if err := checkAndAwardBadges(deviceID); err != nil {
		log.Printf("[Background] Failed to check badges: %v", err)
	}
}

// updateDailyStats updates the daily statistics for a device
func updateDailyStats(deviceID, status string) error {
	// Use UTC date for consistency
	today := time.Now().UTC().Format("2006-01-02")

	var stats models.DeviceStats
	result := database.DB.Where("device_id = ? AND period = ? AND date = ?",
		deviceID, "daily", today).First(&stats)

	if result.Error != nil {
		// Create new stats record for today
		stats = models.DeviceStats{
			DeviceID: deviceID,
			Period:   "daily",
			Date:     today,
		}
	}

	// Allocate minutes to the correct field
	if status == "off" {
		stats.OffTimeMinutes++
		stats.TotalOutages++ // Only increment if this is a status change event
	} else if status == "on" {
		stats.OnTimeMinutes++
	}

	stats.LastUpdated = time.Now().UTC()

	// Upsert the record (create or update)
	return database.DB.Save(&stats).Error
}

// checkAndAwardBadges checks if any badges should be awarded
func checkAndAwardBadges(deviceID string) error {
	// Get device owner
	var device models.Device
	if err := database.DB.Preload("DeviceUsers").First(&device, "device_id = ?", deviceID).Error; err != nil {
		return err
	}

	// For each user associated with the device
	// for _, deviceUser := range device.DeviceUsers {
	// 	// Check for "First Device" badge
	// 	if err := checkFirstDeviceBadge(deviceUser.UserID, deviceID); err != nil {
	// 		log.Printf("Failed to check first device badge: %v", err)
	// 	}

	// 	// Check for "Reliability" badge based on uptime
	// 	if err := checkReliabilityBadge(deviceUser.UserID, deviceID); err != nil {
	// 		log.Printf("Failed to check reliability badge: %v", err)
	// 	}
	// }

	return nil
}

// AwardBadgesAndStreaks checks and assigns badges/streaks for a user/device
func AwardBadgesAndStreaks(userID, deviceID string) error {
	// Fetch all badge configs
	var badgeConfigs []models.BadgesConfig
	if err := database.DB.Find(&badgeConfigs).Error; err != nil {
		return err
	}

	// Fetch device stats (e.g., for current month/day)
	var stats models.DeviceStats
	now := time.Now().UTC()
	month := now.Format("2006-01")
	// day := now.Format("2006-01-02")
	// Example: get monthly stats
	database.DB.Where("device_id = ? AND period = ? AND date LIKE ?", deviceID, "daily", month+"%").Find(&stats)

	// For each badge config, check eligibility
	for _, config := range badgeConfigs {
		var params map[string]interface{}
		if err := json.Unmarshal([]byte(config.Params), &params); err != nil {
			continue // skip invalid config
		}

		eligible := false
		var metadataValue *float64
		var metadataStreak *int

		switch config.Code {
		case "WAHALA_WARRIOR":
			// Endure 10 straight hours of outage
			if stats.LongestOutageMinutes >= int(params["hours"].(float64)*60) {
				eligible = true
				val := float64(stats.LongestOutageMinutes)
				metadataValue = &val
			}
		case "LIGHTS_OUT_LEGEND":
			// 50+ hours of outages in a month
			if stats.TotalOutageMinutes >= int(params["hours"].(float64)*60) {
				eligible = true
				val := float64(stats.TotalOutageMinutes)
				metadataValue = &val
			}
		case "POWER_RESILIENT":
			// 3 or fewer outages in a month
			if stats.TotalOutages <= int(params["outages"].(float64)) {
				eligible = true
				val := float64(stats.TotalOutages)
				metadataValue = &val
			}
			// ... add other badge logic here ...
		}

		if eligible {
			// Check if badge already awarded
			var existing models.UserBadge
			if err := database.DB.Where("user_id = ? AND device_id = ? AND badge_code = ?", userID, deviceID, config.Code).First(&existing).Error; err == nil {
				continue // already awarded
			}

			// Award badge
			badge := models.UserBadge{
				UserID:         userID,
				DeviceID:       deviceID,
				BadgeCode:      config.Code,
				EarnedAt:       now,
				MetadataValue:  metadataValue,
				MetadataStreak: metadataStreak,
			}
			if err := database.DB.Create(&badge).Error; err != nil {
				return err
			}

			// Create notification
			notif := models.Notification{
				UserID:    userID,
				Title:     "Badge Earned!",
				Body:      fmt.Sprintf("You earned the %s: %s", config.Name, config.ShareText),
				IsRead:    false,
				Timestamp: now,
			}
			_ = database.DB.Create(&notif)
		}
	}

	// Streak logic (example for stability streak)
	// Fetch or create streak
	var streak models.UserStreak
	streakType := "stability"
	if err := database.DB.Where("user_id = ? AND device_id = ? AND streak_type = ?", userID, deviceID, streakType).First(&streak).Error; err != nil {
		// Create new streak
		streak = models.UserStreak{
			UserID:        userID,
			DeviceID:      deviceID,
			StreakType:    streakType,
			CurrentLength: 1,
			LongestLength: 1,
			LastUpdated:   now,
			StartedAt:     now,
		}
		_ = database.DB.Create(&streak)
	} else {
		// Update streak
		streak.CurrentLength += 1
		if streak.CurrentLength > streak.LongestLength {
			streak.LongestLength = streak.CurrentLength
		}
		streak.LastUpdated = now
		_ = database.DB.Save(&streak)
	}

	// Award streak badge if milestone reached (e.g., 10 days)
	if streak.CurrentLength == 10 {
		var config models.BadgesConfig
		if err := database.DB.Where("code = ?", "STABILITY_STREAK_10").First(&config).Error; err == nil {
			// Check if badge already awarded
			var existing models.UserBadge
			if err := database.DB.Where("user_id = ? AND device_id = ? AND badge_code = ?", userID, deviceID, config.Code).First(&existing).Error; err != nil {
				// Award badge
				badge := models.UserBadge{
					UserID:         userID,
					DeviceID:       deviceID,
					BadgeCode:      config.Code,
					EarnedAt:       now,
					MetadataStreak: &streak.CurrentLength,
				}
				_ = database.DB.Create(&badge)
				// Create notification
				notif := models.Notification{
					UserID:    userID,
					Title:     "Streak Badge Earned!",
					Body:      fmt.Sprintf("You unlocked a streak badge: %s", config.ShareText),
					IsRead:    false,
					Timestamp: now,
				}
				_ = database.DB.Create(&notif)
			}
		}
	}

	return nil
}
