package dto

// ========================================================================
// REQUEST STRUCTS
// ========================================================================

type CreateBusinessRequest struct {
	BusinessName string  `form:"business_name" binding:"required"`
	Address      string  `form:"address" binding:"required"`
	Latitude     float64 `form:"latitude" binding:"required"`
	Longitude    float64 `form:"longitude" binding:"required"`
	PhoneNumber  string  `form:"phone_number" binding:"required"`
	Description  string  `form:"description"`
}

type UpdateBusinessRequest struct {
	BusinessName string  `form:"business_name"`
	Address      string  `form:"address"`
	Latitude     float64 `form:"latitude"`
	Longitude    float64 `form:"longitude"`
	PhoneNumber  string  `form:"phone_number"`
	Description  string  `form:"description"`
}

// ========================================================================
// RESPONSE STRUCTS
// ========================================================================

// --- [INI RUMAHNYA] Definisikan struct bersama di sini ---
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type ContactPerson struct {
	Name        string `json:"name"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
}

type UserSummary struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	PhoneNumber string `json:"phone_number"`
}
// --- Akhir dari struct bersama ---


type BussinessDetailResponse struct {
	ID            uint           `json:"id"`
	BusinessName  string         `json:"business_name"`
	Role          string         `json:"role"`
	Address       string         `json:"address"`
	Description   string         `json:"description"`
	ImageURL      string         `json:"image_url"`
	Location      Location       `json:"location"`
	ContactPerson ContactPerson  `json:"contact_person"`
	Offers        []OfferSummary `json:"offers"` // Merujuk ke struct di offer_dto.go
}

type BusinessSummary struct {
	ID           uint     `json:"id"`
	BusinessName string   `json:"business_name"`
	Address      string   `json:"address"`
	ImageURL     string   `json:"image_url"`
	Location     Location `json:"location"`
	User         UserSummary `json:"user"`
}