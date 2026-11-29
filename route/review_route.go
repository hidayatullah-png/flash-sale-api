package route

import (
	"github.com/gofiber/fiber/v2"

	"flash-sale-api/app/service"
	"flash-sale-api/helper"
	"flash-sale-api/middleware"
)

func RegisterReviewRoutes(api fiber.Router, svc *service.ReviewService, jwtManager *helper.JWTManager) {
    reviews := api.Group("/reviews")
    reviews.Get("/product/:id", svc.GetReviews)
    reviews.Get("/product/:id/summary", svc.GetRatingSummary)
    reviews.Post("/:id", middleware.RequireAuth(jwtManager), svc.CreateReview)
    reviews.Delete("/:id", middleware.RequireAuth(jwtManager), svc.DeleteReview)
}