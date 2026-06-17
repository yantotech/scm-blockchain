package handlers

import (
	"encoding/json"
	"log"
	"math/big"
	"net/http"
	"regexp"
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

type ScanHandler struct {
	DB       *gorm.DB
	BCClient *blockchain.Client
	Config   *config.AppConfig
}

type RecordScanRequest struct {
	DeviceID        string  `json:"device_id" binding:"required"`
	EncryptedQRPayload string  `json:"qr_payload" binding:"required"`
	Latitude        float64 `json:"latitude" binding:"required"`
	Longitude       float64 `json:"longitude" binding:"required"`
}

type QRPayload struct {
	ProductID string `json:"product_id"`
	TxHash    string `json:"tx_hash"`
}

var uuidRegex = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// RecordScan mencatat pemindaian lokasi baru oleh DISTRIBUTOR
func (h *ScanHandler) RecordScan(c *gin.Context) {
	var req RecordScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid"})
		return
	}

	distributorID, _ := c.Get("user_id")
	distIDStr := distributorID.(string)

	// 1. Pengecekan Device Binding
	var distributor models.User
	if err := h.DB.First(&distributor, "id = ?", distIDStr).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User tidak ditemukan"})
		return
	}

	// First-Time Binding
	if distributor.RegisteredDeviceID == nil {
		h.DB.Model(&distributor).Update("registered_device_id", req.DeviceID)
		distributor.RegisteredDeviceID = &req.DeviceID
		
		// Simpan log audit BINDING untuk transparansi
		txHashMockBind := "0x" + strings.ReplaceAll(uuid.New().String(), "-", "") + "BIND"
		
		// Panggil updateDistributorDevice() di smart contract secara on-chain jika aktif
		if h.BCClient != nil && h.BCClient.Contract != nil && h.Config.ServerWalletPrivateKey != "" {
			auth, err := h.BCClient.GetTransactOpts(h.Config.ServerWalletPrivateKey, h.Config.ChainID)
			if err == nil {
				deviceHashBytes := utils.UuidToBytes32(req.DeviceID)
				tx, errTx := h.BCClient.Contract.UpdateDistributorDevice(auth, distIDStr, deviceHashBytes)
				if errTx == nil {
					txHashMockBind = tx.Hash().Hex()
					log.Printf("[BLOCKCHAIN] Perangkat distributor berhasil di-bind secara on-chain. Hash: %s\n", txHashMockBind)
				} else {
					log.Printf("[BLOCKCHAIN ERROR] Gagal bind perangkat secara on-chain: %v\n", errTx)
				}
			}
		}

		auditLog := models.DeviceAuditLog{
			DistributorID:      distributor.ID,
			ActionByProducerID: distributor.ID, // Aktor pengikatan adalah distributor itu sendiri
			ActionType:         "BINDING",
			NewDeviceID:        &req.DeviceID,
			BlockchainTxHash:   txHashMockBind,
		}
		h.DB.Create(&auditLog)

		log.Printf("[SECURITY] Device %s berhasil di-bind ke Distributor %s", req.DeviceID, distIDStr)
	} else if *distributor.RegisteredDeviceID != req.DeviceID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: Device ID tidak dikenali (DEVICE_NOT_AUTHORIZED)"})
		return
	}

	// 2. Dekripsi Payload QR Code atau langsung gunakan jika merupakan UUID Product ID mentah
	var productID string
	if uuidRegex.MatchString(req.EncryptedQRPayload) {
		productID = req.EncryptedQRPayload
	} else {
		plaintext, err := utils.DecryptAES256GCM(req.EncryptedQRPayload, h.Config.AESSecretKey)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal mendekripsi QR Code atau QR Code tidak valid"})
			return
		}

		var qrData QRPayload
		if err := json.Unmarshal([]byte(plaintext), &qrData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Format QR Code rusak"})
			return
		}
		productID = qrData.ProductID
	}

	// 3. Verifikasi apakah produk ada
	var product models.Product
	if err := h.DB.First(&product, "id = ?", productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan di sistem"})
		return
	}

	// 4. Transaksi Blockchain (Mock / Real)
	txHashMock := "0x" + strings.ReplaceAll(uuid.New().String(), "-", "") + "SCAN" // Default mock hash
	if h.BCClient != nil && h.BCClient.Contract != nil && h.Config.ServerWalletPrivateKey != "" {
		auth, err := h.BCClient.GetTransactOpts(h.Config.ServerWalletPrivateKey, h.Config.ChainID)
		if err != nil {
			log.Printf("[BLOCKCHAIN ERROR] Gagal inisialisasi transactor: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal inisialisasi transaksi blockchain"})
			return
		}

		latInt := big.NewInt(int64(req.Latitude * 1e8))
		lonInt := big.NewInt(int64(req.Longitude * 1e8))
		tsInt := big.NewInt(time.Now().Unix())
		deviceHashBytes := utils.UuidToBytes32(req.DeviceID)

		tx, err := h.BCClient.Contract.UpdateLocation(auth, productID, latInt, lonInt, tsInt, distIDStr, deviceHashBytes)
		if err != nil {
			log.Printf("[BLOCKCHAIN ERROR] Gagal memperbarui lokasi di blockchain: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengirim transaksi ke Blockchain"})
			return
		}
		txHashMock = tx.Hash().Hex()
		log.Printf("[BLOCKCHAIN] Transaksi UpdateLocation Berhasil Dikirim. Hash: %s\n", txHashMock)
	} else {
		log.Printf("[MOCK MODE] Transaksi UpdateLocation disimulasikan. Hash: %s\n", txHashMock)
	}

	// 5. Simpan Log Pemindaian ke SQL
	scanLog := models.ScanLog{
		ProductID:        productID,
		DistributorID:    distIDStr,
		DeviceID:         req.DeviceID,
		Latitude:         req.Latitude,
		Longitude:        req.Longitude,
		ScanTimestamp:    time.Now(),
		BlockchainTxHash: &txHashMock,
	}

	if err := h.DB.Create(&scanLog).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan log pemindaian"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "Lokasi barang berhasil diperbarui",
		"product":   product.ProductName,
		"tx_hash":   txHashMock,
		"scan_time": scanLog.ScanTimestamp,
	})
}

type PublicDecodeRequest struct {
	EncryptedQRPayload string `json:"qr_payload" binding:"required"`
}

// PublicDecodeQR mendekripsi payload QR tanpa perlu login, hanya mengembalikan product_id
func (h *ScanHandler) PublicDecodeQR(c *gin.Context) {
	var req PublicDecodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid"})
		return
	}

	var productID string
	if uuidRegex.MatchString(req.EncryptedQRPayload) {
		productID = req.EncryptedQRPayload
	} else {
		plaintext, err := utils.DecryptAES256GCM(req.EncryptedQRPayload, h.Config.AESSecretKey)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal mendekripsi QR Code atau QR Code tidak valid"})
			return
		}

		var qrData QRPayload
		if err := json.Unmarshal([]byte(plaintext), &qrData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Format QR Code rusak"})
			return
		}
		productID = qrData.ProductID
	}

	c.JSON(http.StatusOK, gin.H{
		"product_id": productID,
	})
}
