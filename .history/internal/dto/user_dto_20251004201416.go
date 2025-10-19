package dto

// ✅ Untuk response GET /profile
type GetProfileResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	PhoneNumber string `json:"phone_number"`
	AvatarURL   string `json:"avatar_url"` // <-- TAMBAHKAN BARIS INI
}

// ✅ Untuk request UPDATE /profile
type UpdateProfileRequest struct {
	Name        *string `json:"name"`
	Email       *string `json:"email" binding:"omitempty,email"`
	PhoneNumber *string `json:"phone_number"`
}

// ✅ Untuk response setelah update
type UpdateProfileResponse struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phone_number"`
}
