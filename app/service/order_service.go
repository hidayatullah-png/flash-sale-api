package service

import (
	"errors"
	"log"
	"time"

	"flash-sale-api/app/model"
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

// Checkout godoc
// @Summary      Checkout flash sale
// @Description  Membuat order dengan row-level lock. Kuota, jadwal, dan harga divalidasi di database.
// @Tags         Orders
// @Accept       json
// @Produce      json
// @Param        body  body      service.CheckoutRequest  true  "Slot dan jumlah pembelian"
// @Success      200   {object}  model.CheckoutResponse
// @Failure      400   {object}  model.APIErrorResponse
// @Failure      401   {object}  model.APIErrorResponse
// @Failure      404   {object}  model.APIErrorResponse
// @Failure      409   {object}  model.APIErrorResponse
// @Failure      500   {object}  model.APIErrorResponse
// @Security     BearerAuth
// @Router       /checkout [post]
func (s *OrderService) Checkout(c *fiber.Ctx) error {
	authUser, ok := helper.CurrentUser(c)
	if !ok || authUser.UserID <= 0 {
		return errJSON(c, fiber.StatusUnauthorized, "token tidak valid atau belum terautentikasi")
	}

	var req CheckoutRequest

	// Parsing Body Request (JSON)
	if err := c.BodyParser(&req); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "format data tidak valid")
	}

	// Validasi kuantitas dasar
	if req.Quantity <= 0 {
		return errJSON(c, fiber.StatusBadRequest, "kuantitas pembelian minimal 1")
	}

	// melanjutkan ke Repository untuk eksekusi Row-Level Locking dengan UserID dari JWT
	orderID, err := s.repo.CheckoutFlashSale(c.Context(), authUser.UserID, req.SlotID, req.Quantity)
	if err != nil {
		// Hanya error bisnis yang pesannya aman untuk dikirim ke client.
		switch {
		case errors.Is(err, repository.ErrSlotNotFound):
			return errJSON(c, fiber.StatusNotFound, err.Error())
		case errors.Is(err, repository.ErrFlashSaleNotStarted),
			errors.Is(err, repository.ErrFlashSaleEnded),
			errors.Is(err, repository.ErrFlashSaleSoldOut):
			return errJSON(c, fiber.StatusConflict, err.Error())
		default:
			log.Printf("[OrderService] Checkout gagal: %v", err)
			return errJSON(c, fiber.StatusInternalServerError, "gagal memproses checkout")
		}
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
	return c.Status(fiber.StatusOK).JSON(model.CheckoutResponse{
		Status:  "success",
		Message: "Berhasil mengamankan barang Flash Sale!",
		OrderID: orderID,
	})
}
