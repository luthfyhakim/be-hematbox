package model

import "time"

type Reservation struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	OfferID   uint      `gorm:"not null" json:"offer_id"`
	Quantity  int       `gorm:"not null" json:"quantity"`
	Status    string    `gorm:"type:enum('pending','confirmed','cancelled');default:'pending'" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User  User  `gorm:"foreignKey:UserID"`
	Offer Offer `gorm:"foreignKey:OfferID"`
}
