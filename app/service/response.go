package service

import (
	"github.com/gofiber/fiber/v2"

	"flash-sale-api/app/model"
	"flash-sale-api/helper"
)

// errJSON adalah satu-satunya cara modul service menulis response error.
// Bentuknya sama dengan ErrorHandler global supaya semua endpoint konsisten.
func errJSON(c *fiber.Ctx, status int, message string) error {
	requestID, _ := c.Locals("requestid").(string)

	return c.Status(status).JSON(model.APIErrorResponse{
		Success:   false,
		Code:      helper.CodeForStatus(status),
		Message:   message,
		RequestID: requestID,
	})
}
