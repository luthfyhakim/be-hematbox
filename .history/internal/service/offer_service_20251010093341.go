package service

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/ultramunnn/Web-HematBox/be/internal/dto"
	"github.com/ultramunnn/Web-HematBox/be/internal/helper"
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
	"github.com/ultramunnn/Web-HematBox/be/internal/repository"
)

func MapOfferToDTO(o model.Offer) dto.OfferResponse {
	return dto.OfferResponse{
		ID:               o.ID,
		Title:            o.Title,
		Description:      o.Description,
		Price:            o.Price,
		TotalPortion:     o.TotalPortion,
		RemainingPortion: o.RemainingPortion,
		PickupStart:      o.PickupStart,
		PickupEnd:        o.PickupEnd,
		ImageURL:         o.ImageURL,
		Status:           o.Status, 
		Business: dto.BusinessSummary{
			ID:           o.Business.ID,
			BusinessName: o.Business.BusinessName,
			Address:      o.Business.Address,
			Latitude:     o.Business.Latitude,
			Longitude:    o.Business.Longitude,
			PhoneNumber:  o.Business.PhoneNumber,
			User: dto.UserSummary{
				ID:          o.Business.User.ID,
				Name:        o.Business.User.Name,
				Email:       o.Business.User.Email,
				Role:        o.Business.User.Role,
				PhoneNumber: o.Business.PhoneNumber,
			},
		},
	}
}

func CreateOffer(businessID uint, req dto.CreateOfferRequest, imagePath string) (*model.Offer, error) {
	start, err := time.Parse(time.RFC3339, req.PickupStart)
	if err != nil {
		return nil, fmt.Errorf("invalid pickup_start format, use RFC3339")
	}

	end, err := time.Parse(time.RFC3339, req.PickupEnd)
	if err != nil {
		return nil, fmt.Errorf("invalid pickup_end format, use RFC3339")
	}

	offer := model.Offer{
		BusinessID:       businessID,
		Title:            req.Title,
		Description:      req.Description,
		Price:            req.Price,
		TotalPortion:     req.TotalPortion,
		RemainingPortion: req.TotalPortion,
		PickupStart:      start,
		PickupEnd:        end,
		ImageURL:         imagePath,
		Status:           req.Status, 
	}

	if err := repository.CreateOffer(&offer); err != nil {
		return nil, err
	}
	return &offer, nil
}

func GetOffers() ([]model.Offer, error) {
	return repository.GetOffers()
}

func GetOfferByID(id uint) (*model.Offer, error) {
	return repository.GetOfferByID(id)
}

func UpdateOffer(id uint, req dto.UpdateOfferRequest, file *multipart.FileHeader) (*model.Offer, error) {
	offer, err := repository.GetOfferByID(id)
	if err != nil {
		return nil, err
	}

	// ✅ parse time jika ada perubahan
	if req.Title != nil {
		offer.Title = *req.Title
	}
	if req.Price != nil {
		offer.Price = *req.Price
	}
	// ✅ langsung assign tanpa time.Parse
	if req.PickupStart != nil {
		offer.PickupStart = *req.PickupStart
	}
	if req.PickupEnd != nil {
		offer.PickupEnd = *req.PickupEnd
	}
	if req.PickupEnd != nil {
		offer.PickupEnd = *req.PickupEnd
	}
	if req.PickupStart != nil {
		offer.PickupStart = *req.PickupStart
	}

	// ✅ ganti image jika upload baru
	if file != nil {
		uploadDir := "uploads/offers"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			return nil, err
		}
		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
		path := filepath.Join(uploadDir, filename)
		if err := helper.SaveUploadedFile(file, path); err != nil {
			return nil, err
		}
		offer.ImageURL = path
	}

	if err := repository.UpdateOffer(offer); err != nil {
		return nil, err
	}
	return offer, nil
}

func DeleteOffer(id uint) error {
	return repository.DeleteOffer(id)
}

// FUNGSI BARU YANG DITAMBAHKAN
// func GetOffersByBusinessID(businessID uint) ([]model.Offer, error) {
// 	return repository.GetOffersByBusinessID(businessID)
// }
func GetOffersByBusinessIDs(businessIDs []uint) ([]model.Offer, error) {
	return repository.GetOffersByBusinessIDs(businessIDs)
}
