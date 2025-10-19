package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ultramunnn/Web-HematBox/be/internal/dto" // DTO bisa dipakai untuk response
	"github.com/ultramunnn/Web-HematBox/be/internal/service"
)

func GetProfile(c *gin.Context) {
	uid, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	userIDFloat, ok := uid.(float64)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID is of invalid type"})
		return
	}

	user, err := service.GetUserByID(uint(userIDFloat))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	response := dto.GetProfileResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		PhoneNumber: user.PhoneNumber,
		Role:        user.Role,
	}

	c.JSON(http.StatusOK, response)
}

func UpdateProfile(c *gin.Context) {
    uidAny, _ := c.Get("user_id")
    userID := uint(uidAny.(float64))

    var req dto.UpdateProfileRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    user, err := service.GetUserByID(userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
        return
    }

    // ✅ Hanya update field yang TIDAK nil
    if req.Name != nil {
        user.Name = *req.Name
    }
    if req.Email != nil {
        user.Email = *req.Email
    }
    if req.PhoneNumber != nil {
        user.PhoneNumber = *req.PhoneNumber
    }

    if err := service.SaveUser(user); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, dto.UpdateProfileResponse{
        Name:        user.Name,
        Email:       user.Email,
        PhoneNumber: user.PhoneNumber,
    })
}
