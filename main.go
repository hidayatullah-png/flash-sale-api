package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"strings"
	"time"

	_ "flash-sale-api/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"flash-sale-api/app/repository"
	"flash-sale-api/app/service"
	"flash-sale-api/app/worker"
	"flash-sale-api/config"
	"flash-sale-api/helper"
	"flash-sale-api/middleware"
	"flash-sale-api/route"
)

// @title                       Flash Sale API
// @version                     1.0
// @description                 API sistem flash sale (PostgreSQL + MongoDB).
// @host                        localhost:3000
// @BasePath                    /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Isi dengan: Bearer <token JWT dari login>
func main() {
	// 1. Muat file .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: File .env tidak ditemukan, menggunakan environment system")
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// Inisialisasi Redis
	redisClient, err := config.NewRedisClient(context.Background())
	if err != nil {
		log.Fatalf("Gagal menginisialisasi Redis: %v", err)
	}
	defer redisClient.Close()

	log.Println("Berhasil terhubung ke Redis!")

	// Inisialisasi Asynq Producer
	asynqClient := worker.NewClient()
	defer asynqClient.Close()

	log.Println("Asynq Producer berhasil diinisialisasi!")

	// 2. Inisiasi Koneksi Database
	dbPool := config.ConnectPostgres()
	defer dbPool.Close()

	// Sesuaikan dengan fungsi buatan Cia yang mengembalikan 2 nilai
	mongoClient, mongoDB := config.ConnectMongo()
	defer mongoClient.Disconnect(context.Background())

	// 3. Inisiasi Fiber
	app := fiber.New(fiber.Config{
		AppName:      "Flash Sale API v1.0",
		ErrorHandler: middleware.ErrorHandler(logger),
	})

	// Middleware global: request id, recover, helmet, CORS, dan request logger.
	middleware.Register(app, logger, os.Getenv("ALLOWED_ORIGINS"))

	// 4. Setup JWT Manager (PUNYA FAZA)
	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET belum disetel di file .env")
	}
	jwtManager := helper.NewJWTManager(jwtSecret, "flash-sale-api", 24*time.Hour)

	// 5. Masukkan Database ke Repository (GABUNGAN BERTIGA)
	orderRepo := repository.NewOrderRepository(dbPool)        // Sukma
	userRepo := repository.NewUserRepository(dbPool)          // Faza
	productRepo := repository.NewProductRepository(dbPool)    // Cia
	reviewRepo := repository.NewReviewRepository(mongoDB)     // Cia
	slotRepo := repository.NewFlashSaleSlotRepository(dbPool) // Cia

	// 6. Masukkan Repository ke Service (GABUNGAN BERTIGA)
	orderService := service.NewOrderService(orderRepo, asynqClient)
	authService := service.NewAuthService(userRepo, jwtManager)
	productService := service.NewProductService(productRepo)

	// Tambahkan productRepo di sini
	reviewService := service.NewReviewService(reviewRepo, productRepo)
	slotService := service.NewFlashSaleSlotService(slotRepo) // Cia
	// 7. Daftarkan Service ke Router (DISESUAIKAN)
	// Pastikan parameter fungsi SetupRoutes di route.go juga diubah untuk menerima semuanya
	route.SetupRoutes(app, orderService, authService, productService, reviewService, slotService, jwtManager)

	// 8. Jalankan Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server berjalan di http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}
