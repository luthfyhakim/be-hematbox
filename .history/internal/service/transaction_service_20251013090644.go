package service

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/ultramunnn/Web-HematBox/be/config/database"
	"github.com/ultramunnn/Web-HematBox/be/internal/dto"
	"github.com/ultramunnn/Web-HematBox/be/internal/model"
	"github.com/ultramunnn/Web-HematBox/be/internal/repository"
)

// ProcessCheckout menangani pembuatan reservasi dan transaksi dalam satu operasi atomik
func ProcessCheckout(userID uint, req dto.CheckoutRequest) (*model.Transaction, error) {
	offer, err := repository.GetOfferByID(req.OfferID)
	if err != nil {
		return nil, fmt.Errorf("penawaran tidak ditemukan")
	}

	// Mulai transaksi database untuk memastikan konsistensi data
	tx := database.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	// Defer a rollback in case of panic
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	 // ▼▼▼ TAMBAHKAN BARIS INI UNTUK MEMBUAT KODE UNIK ▼▼▼
	uniqueCode := generateInvoiceCode()
    // ▲▲▲ PERBAIKAN SELESAI ▲▲▲


	// Buat entri di tabel 'reservations'
	reservation := model.Reservation{
		UserID:   userID,
		OfferID:  req.OfferID,
		Quantity: req.Quantity,
		Status:   "pending",
		// OrderCode: uniqueCode, // <-- BARIS PENTING INI DITAMBAHKAN
		OrderCode: uniqueCode, // Sekarang 'uniqueCode' sudah ada
	}
	// Penting: Gunakan 'tx' bukan 'database.DB'
	if err := repository.CreateReservationInTx(tx, &reservation); err != nil {
		tx.Rollback() // Batalkan jika gagal
		return nil, err
	}

	subtotal := offer.Price * float64(req.Quantity)
	serviceFee := 2000.0 // Contoh biaya layanan
	totalAmount := subtotal + serviceFee

	// Buat entri di tabel 'transactions'
	transaction := model.Transaction{
		ReservationID: reservation.ID,
		// InvoiceCode:   generateInvoiceCode(),
		InvoiceCode:   uniqueCode, // <-- Gunakan kode yang sama dengan OrderCode
		Amount:        totalAmount,
		ServiceFee:    serviceFee,
		PaymentStatus: "pending",
		PaymentMethod: req.PaymentMethod,
	}
	// Penting: Gunakan 'tx' bukan 'database.DB'
	if err := repository.CreateTransaction(tx, &transaction); err != nil {
		tx.Rollback() // Batalkan jika gagal
		return nil, err
	}

	// Jika semua langkah berhasil, simpan permanen
	if err := tx.Commit().Error; err != nil {
		tx.Rollback() // Batalkan jika commit gagal
		return nil, err
	}

	return &transaction, nil
}

// ListUserTransactions mengambil riwayat transaksi untuk user
func ListUserTransactions(userID uint) ([]dto.TransactionResponse, error) {
	transactions, err := repository.GetTransactionsByUserID(userID)
	if err != nil {
		return nil, err
	}

	var dtos []dto.TransactionResponse
	for _, t := range transactions {
		dtos = append(dtos, MapTransactionToDTO(t))
	}
	return dtos, nil
}

// GetInvoiceDetails mengambil detail satu invoice
func GetInvoiceDetails(invoiceCode string) (*dto.TransactionResponse, error) {
	transaction, err := repository.GetTransactionByInvoiceCode(invoiceCode)
	if err != nil {
		return nil, err
	}
	dto := MapTransactionToDTO(*transaction)
	return &dto, nil
}

func generateInvoiceCode() string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	seededRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, 6)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return fmt.Sprintf("HB-%s", string(b))
}

// MapTransactionToDTO mengubah model Transaction ke DTO TransactionResponse
func MapTransactionToDTO(t model.Transaction) dto.TransactionResponse {
	return dto.TransactionResponse{
		ID:            t.ID,
		InvoiceCode:   t.InvoiceCode,
		Amount:        t.Amount,
		ServiceFee:    t.ServiceFee,
		PaymentMethod: t.PaymentMethod,
		PaymentStatus: t.PaymentStatus,
		CreatedAt:     t.CreatedAt,
		PaidAt:        t.PaidAt,
		Reservation: dto.ReservationSummary{
			ID:       t.Reservation.ID,
			Quantity: t.Reservation.Quantity,
			User:     MapUserToSummaryDTO(t.Reservation.User),
			Offer:    MapOfferToSummaryDTO(t.Reservation.Offer),
		},
	}
}

// Fungsi mapper ini mungkin perlu Anda pindahkan ke file yang lebih sesuai
func MapUserToSummaryDTO(u model.User) dto.UserSummary {
	return dto.UserSummary{ID: u.ID, Name: u.Name, Email: u.Email}
}

func MapOfferToSummaryDTO(o model.Offer) dto.OfferSummary {
	return dto.OfferSummary{ID: o.ID, Title: o.Title, Price: o.Price, ImageURL: o.ImageURL}
}