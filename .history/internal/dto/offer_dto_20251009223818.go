package dto

import "time"

// ========================================================================
// REQUEST STRUCTS
// ========================================================================

type CreateOfferRequest struct {
	Title        string  `form:"title" binding:"required"`
	Description  string  `form:"description"`
	Price        float64 `form:"price" binding:"required"`
	TotalPortion int     `form:"total_portion" binding:"required"`
	PickupStart  string  `form:"pickup_start" binding:"required"`
	PickupEnd    string  `form:"pickup_end" binding:"required"`
	Status       string  `form:"status" binding:"required"`
}

type UpdateOfferRequest struct {
	Title            *string    `json:"title,omitempty"`
	Description      *string    `json:"description,omitempty"`
	Price            *float64   `json:"price,omitempty"`
	TotalPortion     *int       `json:"total_portion,omitempty"`
	RemainingPortion *int       `json:"remaining_portion,omitempty"`
	PickupStart      *time.Time `json:"pickup_start,omitempty"`
	PickupEnd        *time.Time `json:"pickup_end,omitempty"`
}

// ========================================================================
// RESPONSE STRUCTS
// ========================================================================

type OfferResponse struct {
	ID               uint            `json:"id"`
	Title            string          `json:"title"`
	Description      string          `json:"description"`
	Price            float64         `json:"price"`
	TotalPortion     int             `json:"total_portion"`
	RemainingPortion int             `json:"remaining_portion"`
	PickupStart      time.Time       `json:"pickup_start"`
	PickupEnd        time.Time       `json:"pickup_end"`
	ImageURL         string          `json:"image_url"`
	Status           string          `json:"status"`
	Business         BusinessSummary `json:"business"` // Merujuk ke struct di business_dto.go
}

// --- [INI RUMAHNYA] Definisikan OfferSummary di sini ---
type OfferSummary struct {
	ID               uint    `json:"id"`
	Title            string  `json:"title"`
	Price            float64 `json:"price"`
	RemainingPortion int     `json:"remaining_portion"`
}