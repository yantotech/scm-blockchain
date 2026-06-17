package handlers

import (
	"encoding/json"
	"log"
	"math/big"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"scm-web/blockchain"
	"scm-web/config"
	"scm-web/models"
	"scm-web/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductHandler struct {
	DB       *gorm.DB
	BCClient *blockchain.Client
	Config   *config.AppConfig
}

type RegisterProductRequest struct {
	ProductName     string  `json:"product_name" binding:"required"`
	OriginLatitude  float64 `json:"origin_latitude" binding:"required"`
	OriginLongitude float64 `json:"origin_longitude" binding:"required"`
	DeviceID        string  `json:"device_id" binding:"required"`
}

// RegisterProduct menangani pendaftaran produk baru oleh PRODUCER.
// Alur: Blockchain-First -> Simpan ke DB -> Enkripsi -> Eksekusi Python -> Return QR
func (h *ProductHandler) RegisterProduct(c *gin.Context) {
	// 1. Validasi Input
	var req RegisterProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid atau data kurang"})
		return
	}

	// Ambil ProducerID dari JWT token (diset oleh middleware)
	producerID, _ := c.Get("user_id")
	producerIDStr := producerID.(string)

	// 1.5. Verifikasi / Binding Device ID untuk PRODUCER
	var producer models.User
	if err := h.DB.First(&producer, "id = ?", producerIDStr).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Producer tidak ditemukan"})
		return
	}

	if producer.RegisteredDeviceID == nil {
		// BINDING PERTAMA KALI: Ikat device ID ini ke producer
		producer.RegisteredDeviceID = &req.DeviceID
		h.DB.Save(&producer)
		log.Printf("[SECURITY] Device %s berhasil di-bind ke Producer %s (Saat Register Product pertama)", req.DeviceID, producerIDStr)
	} else if *producer.RegisteredDeviceID != req.DeviceID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: Device ID tidak dikenali (DEVICE_NOT_AUTHORIZED)"})
		return
	}

	// Generate UUID baru untuk produk ini
	productID := uuid.New().String()

	// 2. Transaksi Blockchain (Blockchain-First)
	txHashMock := "0x" + strings.ReplaceAll(uuid.New().String(), "-", "") + "MOCK" // Default mock hash
	if h.BCClient != nil && h.BCClient.Contract != nil && h.Config.ServerWalletPrivateKey != "" {
		auth, err := h.BCClient.GetTransactOpts(h.Config.ServerWalletPrivateKey, h.Config.ChainID)
		if err != nil {
			log.Printf("[BLOCKCHAIN ERROR] Gagal inisialisasi transactor: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal inisialisasi transaksi blockchain"})
			return
		}

		// Koordinat dikalikan 1e8 dan dikonversi langsung ke *big.Int
		latInt := big.NewInt(int64(req.OriginLatitude * 1e8))
		lonInt := big.NewInt(int64(req.OriginLongitude * 1e8))

		tx, err := h.BCClient.Contract.RegisterProduct(auth, productID, req.ProductName, producerIDStr, latInt, lonInt)
		if err != nil {
			log.Printf("[BLOCKCHAIN ERROR] Gagal mendaftarkan produk di blockchain: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengirim transaksi ke Blockchain"})
			return
		}
		txHashMock = tx.Hash().Hex()
		log.Printf("[BLOCKCHAIN] Transaksi RegisterProduct Berhasil Dikirim. Hash: %s\n", txHashMock)
	} else {
		log.Printf("[MOCK MODE] Transaksi RegisterProduct disimulasikan. Hash: %s\n", txHashMock)
	}

	// 3. Simpan ke Database SQL (Hanya dilakukan jika Blockchain sukses)
	newProduct := models.Product{
		ID:                productID,
		ProductName:       req.ProductName,
		OriginLatitude:    req.OriginLatitude,
		OriginLongitude:   req.OriginLongitude,
		ProducerID:        producerIDStr,
		ProducerSignature: "SIGNED_BY_" + producerIDStr, // Dummy signature
		BlockchainTxHash:  &txHashMock,
		RegisteredAt:      time.Now(),
	}

	if err := h.DB.Create(&newProduct).Error; err != nil {
		// [Penting]: Jika gagal simpan ke SQL, idealnya kita tidak bisa me-rollback blockchain.
		// Namun ini dicatat di log agar bisa di-retry.
		log.Printf("[ERROR] Gagal menyimpan ke SQL: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan ke database"})
		return
	}

	// 4. Enkripsi Payload untuk QR Code
	// Payload berupa JSON kecil berisi ID produk dan Tx Hash sebagai bukti otentik.
	qrPayload := map[string]string{
		"product_id": productID,
		"tx_hash":    txHashMock,
	}
	payloadBytes, _ := json.Marshal(qrPayload)
	
	encryptedPayload, err := utils.EncryptAES256GCM(string(payloadBytes), h.Config.AESSecretKey)
	if err != nil {
		log.Printf("[ERROR] Gagal enkripsi AES: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal enkripsi data QR"})
		return
	}

	// 5. Eksekusi Script Python (QR Generator)
	qrFilename := productID + ".png"

	cmd := exec.Command("python", h.Config.PythonScriptPath,
		"--product-id", productID,
		"--encrypted-payload", encryptedPayload,
		"--output-dir", h.Config.QROutputDir,
		"--logo-path", h.Config.LogoPath,
		"--error-correction", "H",
		"--resolution", "1200",
	)

	// [Catatan Eksekusi]: Jika command ini gagal karena Python tidak terinstall/script tidak ditemukan,
	// kita tangkap errornya dan return peringatan, tapi produk tetap tersimpan.
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("[PYTHON ERROR] Gagal menjalankan QR Generator: %v\nOutput: %s\n", err, string(output))
		// Kita tetap kembalikan success untuk pendaftaran, tapi infokan bahwa QR gagal dibuat
		c.JSON(http.StatusCreated, gin.H{
			"message": "Produk berhasil didaftarkan ke Blockchain dan SQL, namun pembuatan QR Code gagal.",
			"product_id": productID,
			"tx_hash": txHashMock,
			"encrypted_payload": encryptedPayload,
			"python_error": err.Error(),
			"registered_at": newProduct.RegisteredAt,
		})
		return
	}

	// Jika sukses, Python akan mengeluarkan path file.
	// Di antarmuka nanti bisa didownload via /static/qr/<filename>
	qrDownloadURL := "/static/qr/" + qrFilename

	// Update DB dengan URL QR
	h.DB.Model(&models.Product{}).Where("id = ?", productID).Update("qr_download_url", qrDownloadURL)

	// 6. Return Response ke Antarmuka
	c.JSON(http.StatusCreated, gin.H{
		"message":         "Produk berhasil didaftarkan",
		"product_id":      productID,
		"tx_hash":         txHashMock,
		"encrypted_payload": encryptedPayload,
		"qr_download_url": qrDownloadURL,
		"registered_at":   newProduct.RegisteredAt,
	})
}

// GetProductDetails mengambil detail satu produk berdasarkan ID dari database SQL
func (h *ProductHandler) GetProductDetails(c *gin.Context) {
	id := c.Param("id")
	var product models.Product
	if err := h.DB.Preload("Producer").First(&product, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan di database"})
		return
	}
	c.JSON(http.StatusOK, product)
}

// ListProducts mengambil daftar produk yang pernah didaftarkan
func (h *ProductHandler) ListProducts(c *gin.Context) {
	var products []models.Product
	if err := h.DB.Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data produk"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": products})
}

// GetDashboardStats mengembalikan ringkasan data untuk dashboard PRODUCER
func (h *ProductHandler) GetDashboardStats(c *gin.Context) {
	var totalProducts int64
	var totalDistributors int64

	h.DB.Model(&models.Product{}).Count(&totalProducts)
	h.DB.Model(&models.User{}).Where("role = ?", "DISTRIBUTOR").Count(&totalDistributors)

	// Ambil 5 scan terakhir
	var recentScans []models.ScanLog
	h.DB.Preload("Product").Preload("Distributor").Order("scan_timestamp desc").Limit(5).Find(&recentScans)

	c.JSON(http.StatusOK, gin.H{
		"total_products":     totalProducts,
		"total_distributors": totalDistributors,
		"recent_scans":       recentScans,
	})
}
