package repository

import (
	"github.com/ultramunnn/Web-HematBox/be/config/database"
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
	"gorm.io/gorm"
)

// ----------------------
// Create Reservation
// ----------------------
// func CreateReservation(res *model.Reservation) error {
// 	if err := database.DB.Create(res).Error; err != nil {
// 		return err
// 	}
// 	// reload untuk mendapatkan relasi dan update field
// 	return database.DB.
// 		Preload("User").
// 		Preload("Offer").
// 		Preload("Offer.Business").
// 		Preload("Offer.Business.User").
// 		First(res, res.ID).Error
// }

// ----------------------
// Get all reservations (with related Offer & Business & User)
// ----------------------

// ▼▼▼ PERBAIKI FUNGSI INI ▼▼▼
// func CreateReservation(tx *gorm.DB, res *model.Reservation) error {
// 	// Menggunakan 'tx' yang dioper dari service untuk memastikan bagian dari transaksi.
// 	// Logika Preload dan First yang lama sudah dihapus karena tidak perlu.
// 	return tx.Create(res).Error
// }
// ▲▲▲ PERBAIKAN SELESAI ▲▲▲

// ▼▼▼ FUNGSI LAMA UNTUK OPERASI BIASA ▼▼▼
// Fungsi ini tetap ada untuk digunakan di luar proses checkout.
// Hanya menerima satu argumen dan menggunakan koneksi database global.
// ▼▼▼ TAMBAHKAN FUNGSI BARU INI ▼▼▼
// Fungsi ini KHUSUS untuk digunakan di dalam sebuah transaksi database (seperti saat checkout).
// Nama "InTx" menandakan "In Transaction".
func CreateReservationInTx(tx *gorm.DB, res *model.Reservation) error {
	// Menggunakan 'tx' yang dioper dari service, bukan 'database.DB' global.
	return tx.Create(res).Error
}
// ▲▲▲ FUNGSI BARU DITAMBAHKAN ▲▲▲
func CreateReservation(res *model.Reservation) error {
	if err := database.DB.Create(res).Error; err != nil {
		return err
	}
	// reload untuk mendapatkan relasi (jika diperlukan)
	return database.DB.
		Preload("User").
		Preload("Offer").
		Preload("Offer.Business").
		First(res, res.ID).Error
}
// ▲▲▲ FUNGSI LAMA SELESAI ▲▲▲
// ----------------------
// Get all reservations (with related Offer & Business & User)
// ----------------------
func GetReservations() ([]model.Reservation, error) {
	var reservations []model.Reservation
	err := database.DB.
		Preload("User").
		Preload("Offer").
		Preload("Offer.Business").
		Preload("Offer.Business.User").
		Find(&reservations).Error
	return reservations, err
}

// ----------------------
// Get reservation by ID
// ----------------------
func GetReservationByID(id uint) (*model.Reservation, error) {
	var reservation model.Reservation
	err := database.DB.
		Preload("User").
		Preload("Offer").
		Preload("Offer.Business").
		Preload("Offer.Business.User").
		First(&reservation, id).Error
	if err != nil {
		return nil, err
	}
	return &reservation, nil
}

// ----------------------
// Get reservations by User (history user tertentu)
// ----------------------
func GetReservationsByUser(userID uint) ([]model.Reservation, error) {
	var reservations []model.Reservation
	err := database.DB.
		Preload("User").
		Preload("Offer").
		Preload("Offer.Business").
		Preload("Offer.Business.User").
		Where("user_id = ?", userID).
		Find(&reservations).Error
	return reservations, err
}

// ----------------------
// Update status reservation (misal: confirmed, canceled)
// ----------------------
func UpdateReservationStatus(id uint, status string) error {
	return database.DB.Model(&model.Reservation{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// ----------------------
// Delete reservation
// ----------------------
func DeleteReservation(id uint) error {
	return database.DB.Delete(&model.Reservation{}, id).Error
}

// ----------------------
// Get reservations by status
// ----------------------
func GetReservationsByStatus(status string) ([]model.Reservation, error) {
	var reservations []model.Reservation
	query := database.DB.
		Preload("User").
		Preload("Offer").
		Preload("Offer.Business").
		Preload("Offer.Business.User")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Find(&reservations).Error
	return reservations, err
}
