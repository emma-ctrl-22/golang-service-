package services

import (
	"context"
	"gridguard-api/database"
	"gridguard-api/models"
	"log"
	"os"
	"time"

	onesignal "github.com/OneSignal/onesignal-go-api/v5"
)

// getOneSignalClient creates and returns a configured OneSignal client
func getOneSignalClient() (*onesignal.APIClient, string) {
	appID := os.Getenv("ONE_SIGNAL_APP_ID")
	apiKey := os.Getenv("ONE_SIGNAL_API_KEY")

	if appID == "" || apiKey == "" {
		log.Printf("OneSignal configuration missing - APP_ID: %v, API_KEY: %v", appID != "", apiKey != "")
		return nil, ""
	}

	configuration := onesignal.NewConfiguration()
	configuration.UserAgent = "gridguard-api/1.0.0"

	client := onesignal.NewAPIClient(configuration)

	return client, appID
}

// sendOneSignalNotification sends a push notification using OneSignal
func sendOneSignalNotification(playerIDs []string, title, message string) error {
	client, appID := getOneSignalClient()
	if client == nil {
		return nil // Skip if not configured
	}

	// Create auth context for v5 API
	osAuthCtx := context.WithValue(
		context.Background(),
		onesignal.ContextAPIKeys,
		map[string]onesignal.APIKey{
			"app_key": {Key: os.Getenv("ONE_SIGNAL_API_KEY")},
		},
	)

	// Create the notification request
	notification := *onesignal.NewNotification(appID)

	// Set target players using subscription IDs (this is the correct field for OneSignal player IDs)
	notification.IncludeSubscriptionIds = playerIDs

	// Set notification content
	contents := onesignal.NewLanguageStringMap()
	// Set the English content
	contents.SetEn(message)

	// Create nullable wrapper and set it
	nullableContents := onesignal.NewNullableLanguageStringMap(contents)
	notification.Contents = *nullableContents

	// Set notification headings
	headings := onesignal.NewLanguageStringMap()
	// Set the English heading
	headings.SetEn(title)

	// Create nullable wrapper and set it
	nullableHeadings := onesignal.NewNullableLanguageStringMap(headings)
	notification.Headings = *nullableHeadings

	// Send the notification
	resp, r, err := client.DefaultApi.CreateNotification(osAuthCtx).Notification(notification).Execute()

	if err != nil {
		log.Printf("OneSignal API error: %v", err)
		log.Printf("Full HTTP response: %v", r)
		return err
	}

	if resp.Id != nil {
		log.Printf("Successfully sent OneSignal notification to %d players. ID: %s", len(playerIDs), *resp.Id)
	} else {
		log.Printf("Successfully sent OneSignal notification to %d players", len(playerIDs))
	}
	return nil
}

// SendStatusChangeNotification creates notifications for all device users when device status changes
func SendStatusChangeNotification(deviceID, status string) error {
	// Get all users associated with this device
	var deviceUsers []models.DeviceUser
	result := database.DB.Where("device_id = ?", deviceID).Find(&deviceUsers)
	if result.Error != nil {
		return result.Error
	}

	msg := "Device " + deviceID + " is now " + status

	// Send notification to each device user
	for _, deviceUser := range deviceUsers {
		// Check if user has notifications enabled
		var preferences models.Preferences
		prefResult := database.DB.Where("user_id = ?", deviceUser.UserID).First(&preferences)
		if prefResult.Error != nil || !preferences.NotificationsEnabled {
			log.Printf("Skipping notification for user %s - notifications disabled", deviceUser.UserID)
			continue
		}

		// Create notification record
		notification := models.Notification{
			UserID:    deviceUser.UserID,
			Body:      msg,
			Title:     "Device Status Changed",
			IsRead:    false,
			Timestamp: time.Now(),
		}

		if err := database.DB.Create(&notification).Error; err != nil {
			log.Printf("Failed to create notification for user %s: %v", deviceUser.UserID, err)
			continue
		}

		// Get user's push tokens (OneSignal player IDs)
		var pushTokens []models.PushToken
		tokenResult := database.DB.Where("user_id = ?", deviceUser.UserID).Find(&pushTokens)
		if tokenResult.Error != nil {
			log.Printf("Failed to get push tokens for user %s: %v", deviceUser.UserID, tokenResult.Error)
			continue
		}

		// Extract player IDs from push tokens
		var playerIDs []string
		for _, token := range pushTokens {
			playerIDs = append(playerIDs, token.Token)
		}

		// Send push notification via OneSignal if we have player IDs
		if len(playerIDs) > 0 {
			if err := sendOneSignalNotification(playerIDs, "Device Status Changed", msg); err != nil {
				log.Printf("Failed to send OneSignal notification to user %s: %v", deviceUser.UserID, err)
			} else {
				log.Printf("Sent OneSignal notification to user %s with %d tokens", deviceUser.UserID, len(playerIDs))
			}
		} else {
			log.Printf("No push tokens found for user %s - skipping push notification", deviceUser.UserID)
		}

		log.Printf("Notification created for user %s: %s", deviceUser.UserID, msg)
	}

	return nil
}
