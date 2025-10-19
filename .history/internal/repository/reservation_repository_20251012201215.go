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
func CreateReservation(tx *gorm.DB, res *model.Reservation) error {
	// Menggunakan 'tx' yang dioper dari service untuk memastikan bagian dari transaksi.
	// Logika Preload dan First yang lama sudah dihapus karena tidak perlu.
	return tx.Create(res).Error
}
// ▲▲▲ PERBAIKAN SELESAI ▲▲▲

// Fungsi ini untuk operasi create biasa
func CreateReservation(res *model.Reservation) error {
    return database.DB.Create(res).Error
}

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
