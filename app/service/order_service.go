package service

import (
	"log"
	"time"

	"flash-sale-api/app/repository"
	"flash-sale-api/app/worker"
	"flash-sale-api/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
)

type OrderService struct {
	repo        *repository.OrderRepository
	asynqClient *asynq.Client
}

// Inisiasi Service dengan menyuntikkan Repository dan Asynq Client
func NewOrderService(repo *repository.OrderRepository, asynqClient *asynq.Client) *OrderService {
	return &OrderService{
		repo:        repo,
		asynqClient: asynqClient,
	}
}

// Struct untuk menangkap data JSON dari user
type CheckoutRequest struct {
	SlotID   int `json:"slot_id"` // ID dari flash_sale_slots
	Quantity int `json:"quantity"`
}

// Checkout adalah metode yang langsung dipanggil oleh Router Fiber
func (s *OrderService) Checkout(c *fiber.Ctx) error {
	authUser, ok := helper.CurrentUser(c)
	if !ok || authUser.UserID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "Token tidak valid atau belum terautentikasi",
		})
	}

	var req CheckoutRequest

	// Parsing Body Request (JSON)
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Format data tidak valid",
		})
	}

	// Validasi kuantitas dasar
	if req.Quantity <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Kuantitas pembelian minimal 1",
		})
	}

	// melanjutkan ke Repository untuk eksekusi Row-Level Locking dengan UserID dari JWT
	orderID, err := s.repo.CheckoutFlashSale(c.Context(), authUser.UserID, req.SlotID, req.Quantity)
	if err != nil {
		// Jika error karena stok habis, slot tidak aktif/tidak ada, atau aturan bisnis lain
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	// Enqueue Background Task: Auto-Cancel Order jika belum dibayar dalam 15 menit
	if s.asynqClient != nil {
		cancelTask, err := worker.NewOrderCancelTask(orderID, 15*time.Minute)
		if err != nil {
			log.Printf("[OrderService] Gagal membuat task cancel order %d: %v", orderID, err)
		} else {
			info, err := s.asynqClient.Enqueue(cancelTask)
			if err != nil {
				log.Printf("[OrderService] Gagal enqueue cancel task untuk order %d: %v", orderID, err)
			} else {
				log.Printf("[OrderService] Auto-cancel task dijadwalkan (Task ID: %s, Order ID: %d, Delay: 15m)", info.ID, orderID)
			}
		}
	}

	// mengembalikan Response Sukses beserta Order ID
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":   "success",
		"message":  "Berhasil mengamankan barang Flash Sale!",
		"order_id": orderID,
	})
}
