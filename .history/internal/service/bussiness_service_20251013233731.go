package service

import (
	"errors"
	"fmt"

	// "fmt" // Tidak lagi dibutuhkan di sini
	// "mime/multipart" // Tidak lagi dibutuhkan di sini
	// "os" // Tidak lagi dibutuhkan di sini
	// "path/filepath" // Tidak lagi dibutuhkan di sini
	// "time" // Tidak lagi dibutuhkan di sini

	"github.com/ultramunnn/Web-HematBox/be/internal/dto"
	// "github.com/ultramunnn/Web-HematBox/be/internal/helper" // Tidak lagi dibutuhkan di sini
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
	"github.com/ultramunnn/Web-HematBox/be/internal/repository"
)

// ▼▼▼ PERBAIKAN #1: NAMA FUNGSI DIUBAH MENJADI PUBLIK (HURUF KAPITAL) ▼▼▼
// Fungsi ini sekarang bisa diakses dari package 'controller'.
func MapBusinessToDTO(b model.Business) dto.BussinessDetailResponse { // Pastikan 'BussinessDetailResponse' namanya sesuai
	offers := make([]dto.OfferSummary, 0, len(b.Offers))
	for _, o := range b.Offers {
		offers = append(offers, dto.OfferSummary{
			ID:               o.ID,
			Title:            o.Title,
			Price:            o.Price,
			RemainingPortion: o.RemainingPortion,
		})
	}

	return dto.BussinessDetailResponse{
		ID:           b.ID,
		BusinessName: b.BusinessName,
		Role:         b.User.Role,
		Address:      b.Address,
		Description:  b.Description,
		ImageURL:     b.ImageURL,
		Location: dto.Location{
			Latitude:  b.Latitude,
			Longitude: b.Longitude,
		},
		ContactPerson: dto.ContactPerson{
			Name:        b.User.Name,
			PhoneNumber: b.PhoneNumber, // Ambil dari business.PhoneNumber
			Email:       b.User.Email,
		},
		Offers: offers,
	}
}
// ▲▲▲ PERBAIKAN #1 SELESAI ▲▲▲

func CreateBusiness(b *model.Business) error {
	return repository.CreateBusiness(b)
}

func ListBusinesses() ([]model.Business, error) {
	return repository.GetAllBusinesses()
}

func GetBusinessByID(id uint) (*model.Business, error) {
	return repository.GetBusinessByID(id)
}

func GetBusinessesByUserID(userID uint) ([]model.Business, error) {
	return repository.GetBusinessesByUserID(userID)
}

// ▼▼▼ PERBAIKAN #2: SIGNATURE DAN LOGIKA FUNGSI UPDATE DIUBAH ▼▼▼
// Fungsi ini sekarang menerima 1 argumen dan mengembalikan 2 nilai.
// Logika file handling dan otorisasi sudah dipindahkan ke controller.
func UpdateBusiness(business *model.Business) (*model.Business, error) {
	// Tugas service hanya meneruskan ke repository untuk disimpan
	if err := repository.UpdateBusiness(business); err != nil {
		return nil, err
	}
	// Kembalikan objek yang sudah di-update dan error 'nil' (tanda sukses)
	return business, nil
}
// ▲▲▲ PERBAIKAN #2 SELESAI ▲▲▲

func DeleteBusiness(userID, id uint) error {
	b, err := repository.GetBusinessByID(id)
	if err != nil {
		return err
	}
	if b.UserID != userID {
		return errors.New("tidak diizinkan")
	}
	return repository.DeleteBusiness(id)
}

// --- Response DTO (fungsi-fungsi ini sudah benar dan sekarang berfungsi) ---

func GetBusinessDetail(id uint) (*dto.BussinessDetailResponse, error) {
	b, err := repository.GetBusinessByID(id)
	if err != nil {
		return nil, err
	}
	// Menggunakan fungsi mapping yang sudah diperbaiki menjadi publik
	res := MapBusinessToDTO(*b)
	return &res, nil
}

func ListBusinessDetails() ([]dto.BussinessDetailResponse, error) {
	bs, err := repository.GetAllBusinesses()
	if err != nil {
		return nil, err
	}
	result := make([]dto.BussinessDetailResponse, 0, len(bs))
	for _, b := range bs {
		result = append(result, MapBusinessToDTO(b))
	}
	return result, nil
}

func GetBusinessDetailByUserID(userID uint) (*dto.BussinessDetailResponse, error) {
	businesses, err := repository.GetBusinessByUserID(userID)
	if err != nil {
		// return nil, err
		// Jika GORM tidak menemukan record, itu juga akan mengembalikan error
        return nil, fmt.Errorf("no business found for this user: %v", err) // <-- PERBAIKAN 2: Penanganan error
	}
	if len(businesses) == 0 {
		return nil, errors.New("no business found for this user")
	}
	// res := MapBusinessToDTO(businesses[0])
	 // Karena kita sudah mendapatkan satu bisnis, kita tidak perlu mengecek panjang slice
    // Langsung petakan hasilnya ke DTO
    resp := MapBusinessToDTO(*business) // <-- PERBAIKAN 3: Langsung gunakan objek 'business'
	return &res, nil
}