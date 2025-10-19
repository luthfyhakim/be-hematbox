package service

import (
	"fmt"

	"github.com/ultramunnn/Web-HematBox/be/internal/dto"
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
	"github.com/ultramunnn/Web-HematBox/be/internal/repository"
)

// (Fungsi generateOrderCode tetap sama)

// ----------------------
// List all reservations
// ----------------------
func ListReservations() ([]dto.ReservationResponse, error) {
	rs, err := repository.GetReservations()
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReservationResponse, 0, len(rs))
	for _, r := range rs {
		out = append(out, mapReservationToDTO(r))
	}
	return out, nil
}

// ----------------------
// Get reservation by ID
// ----------------------
func GetReservationByID(id uint) (*dto.ReservationResponse, error) {
	r, err := repository.GetReservationByID(id)
	if err != nil {
		return nil, err
	}
	resp := mapReservationToDTO(*r)
	return &resp, nil
}

// ----------------------
// Get reservations by user
// ----------------------
func GetReservationsByUser(userID uint) ([]dto.ReservationResponse, error) {
	rs, err := repository.GetReservationsByUser(userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReservationResponse, 0, len(rs))
	for _, r := range rs {
		out = append(out, mapReservationToDTO(r))
	}
	return out, nil
}

// ▼▼▼ FUNGSI BARU DITAMBAHKAN ▼▼▼
// ----------------------
// Get reservations for a specific business
// ----------------------
func GetBusinessReservations(userID uint) ([]dto.ReservationResponse, error) {
	// 1. Dapatkan profil bisnis berdasarkan userID yang sedang login
	// (Asumsi Anda punya fungsi GetBusinessByUserID di business_repository.go)
	business, err := repository.GetBusinessByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("profil bisnis tidak ditemukan untuk pengguna ini")
	}

	// 2. Gunakan business.ID untuk mengambil semua reservasi yang relevan
	reservations, err := repository.GetReservationsByBusinessID(business.ID)
	if err != nil {
		return nil, err
	}

	// 3. Petakan hasilnya ke DTO
	var dtos []dto.ReservationResponse
	for _, r := range reservations {
		dtos = append(dtos, mapReservationToDTO(r))
	}

	return dtos, nil
}
// ▲▲▲ FUNGSI BARU SELESAI ▲▲▲

// (Sisa fungsi Anda seperti UpdateReservationStatus, CancelReservation, dll. tetap sama)

// ----------------------
// Helper mapping ke DTO
// ----------------------
func mapReservationToDTO(r model.Reservation) dto.ReservationResponse {
	// Buat variabel TransactionSummary agar aman jika relasi Transaction nil
	var transactionSummary dto.TransactionSummary
	if r.Transaction.ID != 0 { // Cek jika transaksi ada
		transactionSummary = dto.TransactionSummary{
			InvoiceCode:   r.Transaction.InvoiceCode,
			PaymentMethod: r.Transaction.PaymentMethod,
			PaymentStatus: r.Transaction.PaymentStatus,
		}
	}

	return dto.ReservationResponse{
		ID:          r.ID,
		OrderCode:   r.OrderCode,
		PickupStart: r.PickupStart,
		PickupEnd:   r.PickupEnd,
		UserID:      r.UserID,
		OfferID:     r.OfferID,
		Quantity:    r.Quantity,
		Status:      r.Status,
		CreatedAt:   r.CreatedAt,
		User: dto.UserSummary{
			ID:          r.User.ID,
			Name:        r.User.Name,
			Email:       r.User.Email,
			Role:        r.User.Role,
			PhoneNumber: r.User.PhoneNumber,
		},
		Offer: dto.OfferSummary{
			ID:               r.Offer.ID,
			Title:            r.Offer.Title,
			Description:      r.Offer.Description,
			Price:            r.Offer.Price,
			RemainingPortion: r.Offer.RemainingPortion,
			ImageURL:         r.Offer.ImageURL,
			PickupStart:      r.Offer.PickupStart,
			PickupEnd:        r.Offer.PickupEnd,
			Business: dto.BusinessSummary{
				ID:           r.Offer.Business.ID,
				BusinessName: r.Offer.Business.BusinessName,
				Address:      r.Offer.Business.Address,
				Latitude:     r.Offer.Business.Latitude,
				Longitude:    r.Offer.Business.Longitude,
				PhoneNumber:  r.Offer.Business.PhoneNumber,
				User: dto.UserSummary{
					ID:          r.Offer.Business.User.ID,
					Name:        r.Offer.Business.User.Name,
					Email:       r.Offer.Business.User.Email,
					Role:        r.Offer.Business.User.Role,
					PhoneNumber: r.Offer.Business.User.PhoneNumber,
				},
			},
		},
		Transaction: transactionSummary, // <-- PERBAIKAN UTAMA DI SINI
	}
}