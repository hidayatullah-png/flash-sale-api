package route

import (
	"github.com/gofiber/fiber/v2"

	"flash-sale-api/app/service"
	"flash-sale-api/helper"
	"flash-sale-api/middleware"
)

func RegisterAuthRoutes(api fiber.Router, svc *service.AuthService, jwtManager *helper.JWTManager) {
	auth := api.Group("/auth")
	auth.Post("/register", svc.Register)
	auth.Post("/login", middleware.LoginRateLimiter(), svc.Login)
	auth.Get("/me", middleware.RequireAuth(jwtManager), svc.Me)
}