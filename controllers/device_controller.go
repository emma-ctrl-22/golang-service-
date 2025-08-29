package controllers

import (
	"gridguard-api/services"
	"gridguard-api/utils"

	"github.com/gofiber/fiber/v2"
)

func LogDeviceVoltageHandler(c *fiber.Ctx) error {
	var input services.LogDeviceVoltageInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	// 1. Fetch device document (critical path)
	_, prevStatus, err := services.GetOrCreateDevice(input.DeviceID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get or create device: " + err.Error()})
	}

	// 2. Infer new status from voltage (critical path)
	newStatus := utils.InferStatusFromVoltage(input.Voltage)

	// 3. Always update timestamps and voltage (critical path)
	err = services.UpdateDeviceTimestampsAndVoltage(input.DeviceID, input.Voltage, newStatus)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update device: " + err.Error()})
	}

	// 4. If status changed, log PowerEvent and send notification (critical path)
	if newStatus != prevStatus {
		// Log PowerEvent
		if err := services.LogPowerEvent(input.DeviceID, newStatus, input.Voltage); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to log power event: " + err.Error()})
		}
		// Send notification (blocking, critical path)
		if err := services.SendStatusChangeNotification(input.DeviceID, newStatus); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to send notification: " + err.Error()})
		}
	}

	// 5. Log voltage to console (always)
	services.LogDeviceVoltage(input)

	// 6. Offload non-critical work (stats, badges) to goroutines
	go services.UpdateStatsAndBadges(input.DeviceID, newStatus)

	return c.JSON(fiber.Map{"message": "Logged successfully"})
}
