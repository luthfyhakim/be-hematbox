package controller

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/ultramunnn/Web-HematBox/be/internal/dto"
	"github.com/ultramunnn/Web-HematBox/be/internal/service"
)

// func CreateOffer(c *gin.Context) {
// 	var req dto.CreateOfferRequest
// 	// if err := c.ShouldBind(&req); err != nil {
// 	// 	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 	// 	return
// 	// }

// 	// GANTI BAGIAN INI: Gunakan ShouldBindWith untuk memastikan data form terbaca dengan benar
// 	if err := c.ShouldBindWith(&req, binding.Form); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	// file, _ := c.FormFile("image_url")
// 	// var imagePath string
// 	// if file != nil {
// 	// 	uploadDir := "uploads/offers"
// 	// 	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
// 	// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 	// 		return
// 	// 	}
// 	// 	filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
// 	// 	imagePath = filepath.Join(uploadDir, filename)

// 	// 	if err := c.SaveUploadedFile(file, imagePath); err != nil {
// 	// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 	// 		return
// 	// 	}
// 	// }

// 	// GANTI KUNCI FILE DI SINI: Ubah "image_url" menjadi "image"
// 	file, _ := c.FormFile("image")
// 	var imagePath string
// 	if file != nil {
// 		uploadDir := "uploads/offers"
// 		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create directory"})
// 			return
// 		}
// 		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
// 		imagePath = filepath.Join(uploadDir, filename)

// 		if err := c.SaveUploadedFile(file, imagePath); err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
// 			return
// 		}
// 	}

// 	uidAny, _ := c.Get("user_id")
// 	roleAny, _ := c.Get("role")
// 	if roleAny != "business" {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "hanya business owner"})
// 		return
// 	}
// 	userID := uint(uidAny.(float64))

// 	// business, err := service.GetBusinessByID(userID)
// 	business, err := service.GetBusinessByUserID(userID)
// 	if err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "business not found"})
// 		return
// 	}

// 	offer, err := service.CreateOffer(business.ID, req, imagePath)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}
// 	c.JSON(http.StatusOK, service.MapOfferToDTO(*offer))
// }

// GANTI FUNGSI LAMA ANDA DENGAN YANG INI
func CreateOffer(c *gin.Context) {
	var req dto.CreateOfferRequest
	if err := c.ShouldBindWith(&req, binding.Form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file, _ := c.FormFile("image")
	var imagePath string
	if file != nil {
		uploadDir := "uploads/offers"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create directory"})
			return
		}
		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
		imagePath = filepath.Join(uploadDir, filename)

		if err := c.SaveUploadedFile(file, imagePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
			return
		}
	}

	uidAny, _ := c.Get("user_id")
	roleAny, _ := c.Get("role")
	if roleAny != "business" {
		c.JSON(http.StatusForbidden, gin.H{"error": "hanya business owner"})
		return
	}
	userID := uint(uidAny.(float64))

	// PERUBAHAN KRUSIAL ADA DI SINI
	business, err := service.GetBusinessByUserID(userID)
	if err != nil {
		log.Printf("Error finding business for user ID %d: %v", userID, err)
		c.JSON(http.StatusNotFound, gin.H{"error": "business profile not found for the logged-in user"})
		return
	}

	offer, err := service.CreateOffer(business.ID, req, imagePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, service.MapOfferToDTO(*offer))
}

func GetOffers(c *gin.Context) {
	offers, err := service.GetOffers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := make([]dto.OfferResponse, 0, len(offers))
	for _, o := range offers {
		resp = append(resp, service.MapOfferToDTO(o))
	}
	c.JSON(http.StatusOK, resp)
}

func GetOfferByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	offer, err := service.GetOfferByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "offer not found"})
		return
	}

	c.JSON(http.StatusOK, service.MapOfferToDTO(*offer))
}

func UpdateOffer(c *gin.Context) {
    idParam := c.Param("id")
    id, _ := strconv.Atoi(idParam)

    var req dto.UpdateOfferRequest
    if err := c.ShouldBind(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // ---- ambil file hanya kalau memang dikirim ----
    file, _ := c.FormFile("image_url") // kalau tidak ada, file == nil

    offer, err := service.UpdateOffer(uint(id), req, file)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, service.MapOfferToDTO(*offer))
}



func DeleteOffer(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	// Ambil data offer dulu supaya kita tahu nama file gambarnya
	offer, err := service.GetOfferByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "offer not found"})
		return
	}

	// Hapus file gambar di local storage
	if offer.ImageURL != "" {
		if err := os.Remove(offer.ImageURL); err != nil && !os.IsNotExist(err) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete image"})
			return
		}
	}

	// Hapus data dari database
	if err := service.DeleteOffer(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "offer deleted"})
}
