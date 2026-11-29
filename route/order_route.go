package route

import (
	"github.com/gofiber/fiber/v2"

	"flash-sale-api/app/service"
	"flash-sale-api/helper"
	"flash-sale-api/middleware"
)

func RegisterOrderRoutes(api fiber.Router, svc *service.OrderService, jwtManager *helper.JWTManager) {
	api.Post("/checkout", middleware.RequireAuth(jwtManager), svc.Checkout)
}