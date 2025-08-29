package controllers

import (
	"gridguard-api/database"
	"gridguard-api/models"

	"github.com/gofiber/fiber/v2"
)

// CreateBadgesConfigHandler handles creation of new badge configs
func CreateBadgesConfigHandler(c *fiber.Ctx) error {
	var input models.BadgesConfig
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	if input.Code == "" || input.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Code and Name are required"})
	}

	result := database.DB.Create(&input)
	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": result.Error.Error()})
	}

	return c.JSON(input)
}
