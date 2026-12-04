package middleware

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"flash-sale-api/app/model"
	"flash-sale-api/helper"
)

// ErrorHandler adalah satu-satunya tempat response error ditulis.
// Semua handler cukup mengembalikan *helper.AppError, lalu di sini
// status HTTP, kode error, dan request ID-nya diseragamkan.
func ErrorHandler(logger *slog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		requestID, _ := c.Locals("requestid").(string)

		var appErr *helper.AppError
		if errors.As(err, &appErr) {
			if appErr.Status >= fiber.StatusInternalServerError {
				logger.Error("request_error",
					slog.String("request_id", requestID),
					slog.String("method", c.Method()),
					slog.String("path", c.Path()),
					slog.Any("error", appErr),
				)
			}
			return c.Status(appErr.Status).JSON(model.APIErrorResponse{
				Success:   false,
				Code:      appErr.Code,
				Message:   appErr.Message,
				Fields:    appErr.Fields,
				RequestID: requestID,
			})
		}

		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			return c.Status(fiberErr.Code).JSON(model.APIErrorResponse{
				Success:   false,
				Code:      helper.CodeForStatus(fiberErr.Code),
				Message:   fiberErr.Message,
				RequestID: requestID,
			})
		}

		logger.Error("unhandled_error",
			slog.String("request_id", requestID),
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Any("error", err),
		)
		return c.Status(fiber.StatusInternalServerError).JSON(model.APIErrorResponse{
			Success:   false,
			Code:      helper.CodeInternal,
			Message:   "terjadi kesalahan pada server",
			RequestID: requestID,
		})
	}
}
