package dto

import "time"

// Request ketika user membuat reservasi
type CreateReservationRequest struct {
	OfferID  uint `json:"offer_id" binding:"required"`
	Quantity int  `json:"quantity" binding:"required,min=1"`
}

// Response saat menampilkan 1 atau banyak reservasi
type ReservationResponse struct {
	ID        uint         `json:"id"`
	OrderCode   string       `json:"order_code"`  
	PickupStart time.Time    `json:"pickup_start"`
	PickupEnd   time.Time    `json:"pickup_end"`  
	UserID    uint         `json:"user_id"`
	OfferID   uint         `json:"offer_id"`
	Quantity  int          `json:"quantity"`
	Status    string       `json:"status"`
	CreatedAt time.Time    `json:"created_at"`
	User      UserSummary  `json:"user"`
	Offer     OfferSummary `json:"offer"`
}

// Request untuk update status reservasi
type UpdateReservationStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending confirmed cancelled"`
}
