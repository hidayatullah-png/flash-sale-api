package helper

import (
	"context"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

// requestTimeout dipakai untuk operasi yang menyentuh database eksternal.
// Jangan terlalu kecil: koneksi pertama ke Supabase pooler bisa makan beberapa detik.
const requestTimeout = 15 * time.Second

func RequestContext(c *fiber.Ctx) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.UserContext(), requestTimeout)
}

func ParamID(c *fiber.Ctx) (int, bool) {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id < 1 {
		return 0, false
	}
	return id, true
}
