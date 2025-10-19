package controller

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/ultramunnn/Web-HematBox/be/internal/dto"
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
	"github.com/ultramunnn/Web-HematBox/be/internal/service"
)

// POST /api/v1/businesses
func CreateBusiness(c *gin.Context) {
	if c.GetString("role") != "business" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Hanya pemilik bisnis"})
		return
	}

	var req dto.CreateBusinessRequest
	// if err := c.ShouldBind(&req); err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	// 	return
	// }
	// GANTI menjadi ShouldBindWith(binding.Form) untuk menerima form-data
    if err := c.ShouldBindWith(&req, binding.Form); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }


	// file, err := c.FormFile("image_url")
	file, err := c.FormFile("image")
	if err != nil && !errors.Is(err, http.ErrMissingFile) {
		log.Println("FormFile error:", err)
	}

	var imagePath string
	if file != nil {
		uploadDir := "uploads/business"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

        // 1. Ganti spasi di nama file dengan tanda hubung (-)
        cleanFilename := strings.ReplaceAll(filepath.Base(file.Filename), " ", "-")
        filename := fmt.Sprintf("%d-%s", time.Now().Unix(), cleanFilename)
		// filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
		// imagePath = filepath.Join(uploadDir, filename)
		  // VVV UBAH MENJADI SEPERTI INI VVV
        // ToSlash akan memastikan path selalu menggunakan '/', tidak peduli sistem operasinya
        imagePath = filepath.ToSlash(filepath.Join(uploadDir, filename))

		if err := c.SaveUploadedFile(file, imagePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	userID := uint(c.GetFloat64("user_id"))
	b := model.Business{
		UserID:       userID,
		BusinessName: req.BusinessName,
		Address:      req.Address,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		PhoneNumber:  req.PhoneNumber,
		ImageURL:     imagePath,
	}

	if err := service.CreateBusiness(&b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	detail, err := service.GetBusinessDetail(b.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, detail)
}

// GET /api/v1/businesses
func ListBusinesses(c *gin.Context) {
	res, err := service.ListBusinessDetails()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// GET /api/v1/businesses/:id
func GetBusinessByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	res, err := service.GetBusinessDetail(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Business not found"})
		return
	}
	c.JSON(http.StatusOK, res)
}

// PUT /api/v1/businesses/:id
func UpdateBusiness(c *gin.Context) {
	if c.GetString("role") != "business" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Hanya pemilik bisnis"})
		return
	}
	id, _ := strconv.Atoi(c.Param("id"))

	b, err := service.GetBusinessByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Business not found"})
		return
	}

	var req dto.UpdateBusinessRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Handle image upload
	file, _ := c.FormFile("image_url")
	if file != nil {
		// If there's an existing image, delete it
		if b.ImageURL != "" {
			if err := os.Remove(b.ImageURL); err != nil && !os.IsNotExist(err) {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete old image"})
				return
			}
		}

		uploadDir := "uploads/business"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
		imagePath := fmt.Sprintf("/uploads/business/%s", filename)
		fullPath := filepath.Join(".", imagePath)

		if err := c.SaveUploadedFile(file, fullPath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		b.ImageURL = imagePath
	}

	if req.BusinessName != "" {
		b.BusinessName = req.BusinessName
	}
	if req.Address != "" {
		b.Address = req.Address
	}
	if req.PhoneNumber != "" {
		b.PhoneNumber = req.PhoneNumber
	}
	if req.Latitude != 0 {
		b.Latitude = req.Latitude
	}
	if req.Longitude != 0 {
		b.Longitude = req.Longitude
	}

	userID := uint(c.GetFloat64("user_id"))
	if err := service.UpdateBusiness(userID, b, file); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	detail, err := service.GetBusinessDetail(b.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, detail)
}

// DELETE /api/v1/businesses/:id
func DeleteBusiness(c *gin.Context) {
	if c.GetString("role") != "business" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Hanya pemilik bisnis"})
		return
	}
	id, _ := strconv.Atoi(c.Param("id"))
	userID := uint(c.GetFloat64("user_id"))

	// Get business first to check image
	business, err := service.GetBusinessByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Business not found"})
		return
	}

	// Delete image file if exists
	if business.ImageURL != "" {
		fullPath := filepath.Join(".", business.ImageURL)
		if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete image"})
			return
		}
	}

	if err := service.DeleteBusiness(userID, uint(id)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Business deleted"})
}

// ▼▼▼ TAMBAHKAN FUNGSI BARU INI ▼▼▼
// GET /api/v1/businesses/me
func GetMyBusinessProfile(c *gin.Context) {
    // Ambil user ID dari token JWT yang sudah diproses oleh middleware
    userID := uint(c.GetFloat64("user_id"))

    // Panggil service untuk mendapatkan detail bisnis berdasarkan user ID
    detail, err := service.GetBusinessDetailByUserID(userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Profil bisnis tidak ditemukan"})
        return
    }

    c.JSON(http.StatusOK, detail)
}
// ▲▲▲ TAMBAHKAN FUNGSI BARU INI ▲▲▲
// func GetMyBusinessOffers(c *gin.Context) {
// 	uidAny, _ := c.Get("user_id")
// 	userID := uint(uidAny.(float64))

// 	// 1. Cari dulu profil bisnis berdasarkan user yang login
// 	business, err := service.GetBusinessByUserID(userID)
// 	if err != nil {
// 		log.Printf("Error finding business for user ID %d: %v", userID, err)
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Business profile not found for the logged-in user"})
// 		return
// 	}

// 	// 2. Ambil semua penawaran berdasarkan ID bisnis yang ditemukan
// 	offers, err := service.GetOffersByBusinessID(business.ID)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch offers"})
// 		return
// 	}

// 	// 3. Mapping hasilnya ke DTO dan kirim sebagai response
// 	resp := make([]dto.OfferResponse, 0, len(offers))
// 	for _, o := range offers {
// 		resp = append(resp, service.MapOfferToDTO(o))
// 	}

// 	c.JSON(http.StatusOK, resp)
// }
func GetMyBusinessOffers(c *gin.Context) {
	uidAny, _ := c.Get("user_id")
	userID := uint(uidAny.(float64))

	// 1. Ambil SEMUA bisnis milik user
	businesses, err := service.GetBusinessesByUserID(userID)
	if err != nil {
		log.Printf("Error finding businesses for user ID %d: %v", userID, err)
		c.JSON(http.StatusNotFound, gin.H{"error": "No business profile found for the logged-in user"})
		return
	}

    // Jika user tidak punya bisnis sama sekali
	if len(businesses) == 0 {
		c.JSON(http.StatusOK, []dto.OfferResponse{}) // Kembalikan array kosong
		return
	}

	// 2. Kumpulkan semua ID bisnis ke dalam sebuah slice
	var businessIDs []uint
	for _, b := range businesses {
		businessIDs = append(businessIDs, b.ID)
	}

	// 3. Ambil semua penawaran yang 'business_id'-nya ada di dalam slice 'businessIDs'
	offers, err := service.GetOffersByBusinessIDs(businessIDs) // Kita butuh fungsi baru ini
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch offers"})
		return
	}

	// 4. Mapping dan kirim response (tetap sama)
	resp := make([]dto.OfferResponse, 0, len(offers))
	for _, o := range offers {
		resp = append(resp, service.MapOfferToDTO(o))
	}
	c.JSON(http.StatusOK, resp)
}