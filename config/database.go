package config

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectPostgres() *pgxpool.Pool {
	dbURL := strings.TrimSpace(os.Getenv("DB_URL"))
	if dbURL == "" {
		log.Fatal("DB_URL belum disetel di file .env")
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Gagal menyambung ke database: %v", err)
	}

	// pgxpool.New hanya menyiapkan pool, belum benar-benar menghubungi database.
	// Ping di sini membuat koneksi pertama (yang paling lambat) terjadi saat startup,
	// bukan di dalam request pengguna.
	pingCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		log.Fatalf("Gagal memverifikasi koneksi PostgreSQL: %v", err)
	}

	log.Println("Berhasil terhubung ke Supabase PostgreSQL!")
	return pool
}
