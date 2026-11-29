package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"

	"flash-sale-api/app/service"
	"flash-sale-api/helper"
)

func SetupRoutes(
	app *fiber.App,
	orderService *service.OrderService,
	authService *service.AuthService,
	productService *service.ProductService,
	reviewService *service.ReviewService,
	slotService *service.FlashSaleSlotService,
	jwtManager *helper.JWTManager,
) {
	app.Get("/swagger/*", swagger.HandlerDefault)

	api := app.Group("/api/v1")

	RegisterAuthRoutes(api, authService, jwtManager)
	RegisterProductRoutes(api, productService, jwtManager)
	RegisterReviewRoutes(api, reviewService, jwtManager)
	RegisterFlashSaleSlotRoutes(api, slotService, jwtManager)
	RegisterOrderRoutes(api, orderService, jwtManager)
}