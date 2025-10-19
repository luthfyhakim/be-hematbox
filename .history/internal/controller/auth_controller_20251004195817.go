package controller

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/ultramunnn/Web-HematBox/be/internal/dto"
	"github.com/ultramunnn/Web-HematBox/be/internal/helper"
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
	"github.com/ultramunnn/Web-HematBox/be/internal/service"
)

// --------------------
// Register
// --------------------
func Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := model.User{
		Name:        req.Name,
		Email:       req.Email,
		Role:        req.Role,
		PhoneNumber: req.PhoneNumber,
	}

	if err := service.Register(&user, req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Registrasi berhasil"})
}

// --------------------
// Login: return access & refresh token
// --------------------
func Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ✅ cukup tangkap user dan token
	user, accessToken, err := service.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// ✅ generate refresh token di controller
	refreshToken, err := helper.GenerateRefreshToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate refresh token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login sukses",
		"data": gin.H{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
		},
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// --------------------
// Refresh: kirim refresh_token -> balikan access_token baru
// --------------------
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token required"})
		return
	}

	token, err := helper.VerifyRefreshToken(req.RefreshToken)
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}

	claims := token.Claims.(jwt.MapClaims)
	uid := uint(claims["user_id"].(float64))

	// ambil data user agar role selalu up to date
	user, err := service.GetUserByID(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	newAccess, err := helper.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate access token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": newAccess,
	})
}

// --------------------
// Lupa Password: kirim email -> send link reset
// --------------------
// POST /api/v1/auth/forgot-password
func ForgotPassword(c *gin.Context) {
	var body struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Service handles "email not found" safely
	if err := service.RequestPasswordReset(body.Email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memproses permintaan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Jika email terdaftar, link reset sudah dikirim"})
}

// POST /api/v1/auth/reset-password
func ResetPassword(c *gin.Context) {
	var body struct {
		Token       string `json:"token" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := service.ResetUserPassword(body.Token, body.NewPassword); err != nil {
		if err == service.ErrInvalidOrExpiredToken {
			c.JSON(http.StatusBadRequest, gin.H{"error": "token tidak valid atau kadaluarsa"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mereset password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password berhasil direset"})
}

// ▼▼▼ TAMBAHKAN FUNGSI BARU INI SECARA LENGKAP ▼▼▼

// PUT /api/v1/auth/profile
func UpdateProfile(c *gin.Context) {
	userID := uint(c.GetFloat64("user_id"))

	user, err := service.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Binding data teks dari form multipart
	user.Name = c.PostForm("name")
	user.Email = c.PostForm("email")
	user.PhoneNumber = c.PostForm("phone_number")

	// Handle upload file avatar
	file, err := c.FormFile("avatar")
	if err == nil { // Hanya proses jika ada file baru yang di-upload
		uploadDir := "uploads/avatars"
		if err := os.MkdirAll(uploadDir, 0o755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat direktori"})
			return
		}

		// Opsional: Hapus avatar lama jika ada
		if user.AvatarURL != "" {
			os.Remove(user.AvatarURL)
		}
		
		// Membersihkan nama file dari spasi dan karakter aneh
		cleanFilename := strings.ReplaceAll(filepath.Base(file.Filename), " ", "-")
		filename := fmt.Sprintf("%d-%s", time.Now().Unix(), cleanFilename)
		avatarPath := filepath.ToSlash(filepath.Join(uploadDir, filename))

		// Simpan file baru
		if err := c.SaveUploadedFile(file, avatarPath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan file"})
			return
		}
		// Update path avatar di model
		user.AvatarURL = avatarPath
	}

	// Panggil service untuk menyimpan semua perubahan ke database
	if err := service.UpdateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui profil"})
		return
	}

	// Kembalikan respons sukses dengan data pengguna yang sudah diperbarui
	c.JSON(http.StatusOK, gin.H{"message": "Profil berhasil diperbarui", "data": user})
}