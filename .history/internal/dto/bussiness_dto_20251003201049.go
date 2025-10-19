package dto

type CreateBusinessRequest struct {
	BusinessName string  `form:"business_name" binding:"required"`
	Address      string  `form:"address" binding:"required"`
	Latitude     float64 `form:"latitude" binding:"required"`
	Longitude    float64 `form:"longitude" binding:"required"`
	PhoneNumber  string  `form:"phone_number" binding:"required"`
}

type UpdateBusinessRequest struct {
	BusinessName string  `form:"business_name"`
	Address      string  `form:"address"`
	Latitude     float64 `form:"latitude"`
	Longitude    float64 `form:"longitude"`
	PhoneNumber  string  `form:"phone_number"`
}

// Struct untuk contact person di dalam response
// ANDA PERLU MENAMBAHKAN STRUCT INI
type ContactPerson struct {
	Name        string `json:"name"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"` // <-- TAMBAHKAN FIELD INI
}

// Anda mungkin juga memerlukan struct-struct ini yang direferensikan di atas
// Pastikan struct ini sudah ada di file Anda

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type OfferSummary struct {
	ID               uint   `json:"id"`
	Title            string `json:"title"`
	Price            int    `json:"price"`
	RemainingPortion int    `json:"remaining_portion"`
}


// Struct utama untuk response detail bisnis
type BussinessDetailResponse struct {
	ID            uint           `json:"id"`
	BusinessName  string         `json:"business_name"`
	Role          string         `json:"role"`
	Address       string         `json:"address"`
	Description   string         `json:"description"`   // <-- TAMBAHKAN FIELD INI
	ImageURL      string         `json:"image_url"`
	Location      Location       `json:"location"`
	ContactPerson ContactPerson  `json:"contact_person"`
	Offers        []OfferSummary `json:"offers"` // Gunakan []interface{} jika offers bisa berisi apa saja
}
