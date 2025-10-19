package main

import (
	"fmt"
	"log"
	"os" // <-- Pastikan os di-import

	// JANGAN HAPUS IMPORT LAINNYA
	"github.com/ultramunnn/Web-HematBox/be/config/database"
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
	"github.com/ultramunnn/Web-HematBox/be/internal/router"
)

func main() {
	// HAPUS SEMUA KODE TENTANG godotenv

	// GANTIKAN DENGAN INI (HARDCODE)
	os.Setenv("DB_USER", "root")
	os.Setenv("DB_PASS", "root1234") // <-- ISI PASSWORD ANDA DI SINI JIKA ADA
	os.Setenv("DB_NAME", "hematbox")
	os.Setenv("DB_HOST", "127.0.0.1")
	os.Setenv("DB_PORT", "3306")
	os.Setenv("JWT_SECRET", "rahasiawal") // Tambahan untuk JWT
	os.Setenv("JWT_REFRESH_SECRET", "rahasiayangberbeda")

	// Lanjutkan sisa program seperti biasa
	database.InitDB()

	err := database.DB.AutoMigrate(
		&model.User{},
		&model.Business{},
		&model.Offer{},
		&model.PasswordReset{},
		&model.Reservation{},
		&model.Transaction{}, // Tambahkan model baru di sini
	)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	fmt.Println("Migration completed successfully!")

	r := router.SetupRouter()
	r.Run(":8080")
}
