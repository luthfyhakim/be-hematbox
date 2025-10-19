package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"

	"github.com/ultramunnn/Web-HematBox/be/config/database"
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
	"github.com/ultramunnn/Web-HematBox/be/internal/router"
)

func main() {
	// Koneksi ke DB
	// Memuat file .env dari folder induk (satu tingkat di atas)
	err := godotenv.Load("../.env") // <-- INI PERBAIKANNYA
	if err != nil {
		log.Println("Peringatan: Tidak dapat menemukan file .env, membaca dari environment sistem")
	}

	database.InitDB()

	// Auto-migrate tabel
	err = database.DB.AutoMigrate(
		&model.User{},
		&model.Business{},
		&model.Offer{},
		&model.PasswordReset{},
		&model.Reservation{},
	)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	fmt.Println("Migration completed successfully!")

	r := router.SetupRouter()
	for _, ri := range r.Routes() {
		println(ri.Method, ri.Path)
	}
	r.Run(":8080")
}