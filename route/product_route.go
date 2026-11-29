package route

import (
	"github.com/gofiber/fiber/v2"

	"flash-sale-api/app/service"
	"flash-sale-api/helper"
	"flash-sale-api/middleware"
)

func RegisterProductRoutes(api fiber.Router, svc *service.ProductService, jwtManager *helper.JWTManager) {
	products := api.Group("/products")
	products.Get("/", svc.GetProducts)
	products.Get("/:id", svc.GetProduct)
	products.Post("/", middleware.RequireAuth(jwtManager), svc.CreateProduct)
	products.Put("/:id", middleware.RequireAuth(jwtManager), svc.UpdateProduct)
	products.Delete("/:id", middleware.RequireAuth(jwtManager), svc.DeleteProduct)
}