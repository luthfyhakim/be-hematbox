package router

import (
	"github.com/gin-contrib/cors" // <-- 1. TAMBAHKAN IMPORT INI
	"github.com/ultramunnn/Web-HematBox/be/internal/controller"
	"github.com/ultramunnn/Web-HematBox/be/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()


	// 2. TAMBAHKAN BLOK KONFIGURASI CORS DI SINI
	// ==========================================================
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:5173"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	r.Use(cors.New(config))
	// ==========================================================
 // ▼▼▼ TAMBAHKAN BARIS INI ▼▼▼
    // Baris ini membuat folder 'uploads' bisa diakses dari URL
    // Contoh: http://localhost:8080/uploads/business/namafile.jpg
    r.Static("/uploads", "./uploads")
    // ▲▲▲ TAMBAHKAN BARIS INI ▲▲▲
	// Prefix API v1
	// ----------------------------
	api := r.Group("/api/v1")
	{
		// Group Auth
		auth := api.Group("/auth")
		{
			auth.POST("/register", controller.Register)
			auth.POST("/login", controller.Login)
			auth.POST("/refresh", controller.Refresh)
			auth.GET("/profile", middleware.AuthRequired(), controller.GetProfile)
			auth.PUT("/profile", middleware.AuthRequired(), controller.UpdateProfile)
			auth.POST("/forgot-password", controller.ForgotPassword)
			// auth.POST("/reset-password", controller.ResetPassword)
			// --- [PERBAIKAN UTAMA] ---
			// Middleware ditambahkan di sini agar controller bisa menerima user_id
			// untuk skenario "ganti password" saat user sudah login.
			auth.POST("/reset-password", middleware.AuthRequired(), controller.ResetPassword)

		}
 // ▼▼▼ TAMBAHKAN BARIS INI SESUAI INSTRUKSI ▼▼▼
    business.GET("/me/offers", controller.GetMyBusinessOffers)
    // ▲▲▲ TAMBAHKAN BARIS INI SESUAI INSTRUKSI ▲▲▲
	
		// --- Business ---
		business := api.Group("/businesses", middleware.AuthRequired())
		{
			business.POST("", controller.CreateBusiness)       // create
			business.GET("", controller.ListBusinesses)        // list all

			  // ▼▼▼ TAMBAHKAN BARIS INI ▼▼▼
    business.GET("/me", controller.GetMyBusinessProfile) 
    // ▲▲▲ TAMBAHKAN BARIS INI ▲▲▲
	
			business.GET("/:id", controller.GetBusinessByID)   // detail
			business.PUT("/:id", controller.UpdateBusiness)    // update
			business.DELETE("/:id", controller.DeleteBusiness) // delete
		}

		// --- Business ---
		offers := api.Group("/offers", middleware.AuthRequired())
		{
			offers.POST("", controller.CreateOffer)
			offers.GET("", controller.GetOffers)
			offers.GET("/:id", controller.GetOfferByID)
			offers.PUT("/:id", controller.UpdateOffer)
			offers.DELETE("/:id", controller.DeleteOffer)
		}

		reserv := api.Group("/reservations", middleware.AuthRequired())
		{
			reserv.POST("", controller.CreateReservation)
			reserv.GET("", controller.ListReservations)
			reserv.GET("/filter", controller.FilterReservations)
			reserv.GET("/history", controller.GetUserReservationHistory)
			reserv.GET("/:id", controller.GetReservationByID)
			reserv.PUT("/:id/status", controller.UpdateReservationStatus)
			reserv.DELETE("/:id", controller.CancelReservation)
		}

	}
	return r
}
