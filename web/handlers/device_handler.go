package handlers

import (
	"log"
	"net/http"
	"strings"

	"scm-web/blockchain"
	"scm-web/config"
	"scm-web/models"
	"scm-web/utils"

	"github.com/ethereum/go-ethereum/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DeviceHandler struct {
	DB       *gorm.DB
	BCClient *blockchain.Client
	Config   *config.AppConfig
}

type CreateDistributorRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// CreateDistributor dipanggil oleh Producer untuk membuatkan akun distributor lapangan
func (h *DeviceHandler) CreateDistributor(c *gin.Context) {
	var req CreateDistributorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid"})
		return
	}

	hashedPassword, _ := utils.HashPassword(req.Password)

	newUser := models.User{
		ID:           uuid.New().String(),
		Username:     req.Username,
		PasswordHash: hashedPassword,
		Role:         "DISTRIBUTOR",
		// RegisteredDeviceID: Sengaja kosong agar di-bind saat distributor login pertama kali
	}

	if err := h.DB.Create(&newUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat distributor, username mungkin sudah dipakai"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Distributor berhasil dibuat",
		"user_id": newUser.ID,
	})
}

// ListDistributors dipanggil oleh Producer untuk melihat data distributor (misal untuk fitur reset device)
func (h *DeviceHandler) ListDistributors(c *gin.Context) {
	var users []models.User
	h.DB.Where("role = ?", "DISTRIBUTOR").Find(&users)
	c.JSON(http.StatusOK, gin.H{"data": users})
}

type ResetDeviceRequest struct {
	DistributorID string `json:"distributor_id" binding:"required"`
}

// ResetDevice dipanggil oleh Producer saat HP distributor hilang
// Tindakan ini akan melepas ikatan (binding) agar HP baru bisa dipakai
func (h *DeviceHandler) ResetDevice(c *gin.Context) {
	var req ResetDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid"})
		return
	}

	producerID, _ := c.Get("user_id")
	prodIDStr := producerID.(string)

	var distributor models.User
	if err := h.DB.First(&distributor, "id = ?", req.DistributorID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Distributor tidak ditemukan"})
		return
	}

	oldDeviceID := distributor.RegisteredDeviceID

	// Lepas ikatan perangkat di SQL
	if err := h.DB.Model(&distributor).Update("registered_device_id", nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mereset perangkat"})
		return
	}

	// Panggil updateDistributorDevice() di smart contract secara on-chain jika aktif
	txHashMock := "0x" + strings.ReplaceAll(uuid.New().String(), "-", "") + "RESET"
	if h.BCClient != nil && h.BCClient.Contract != nil && h.Config.ServerWalletPrivateKey != "" {
		auth, err := h.BCClient.GetTransactOpts(h.Config.ServerWalletPrivateKey, h.Config.ChainID)
		if err == nil {
			tx, errTx := h.BCClient.Contract.UpdateDistributorDevice(auth, distributor.ID, [32]byte{0})
			if errTx == nil {
				txHashMock = tx.Hash().Hex()
				log.Printf("[BLOCKCHAIN] Perangkat distributor berhasil di-reset secara on-chain. Hash: %s\n", txHashMock)
			} else {
				log.Printf("[BLOCKCHAIN ERROR] Gagal reset perangkat secara on-chain: %v\n", errTx)
			}
		}
	}

	// Simpan log audit untuk transparansi
	auditLog := models.DeviceAuditLog{
		DistributorID:      distributor.ID,
		ActionByProducerID: prodIDStr,
		ActionType:         "RESET",
		OldDeviceID:        oldDeviceID,
		BlockchainTxHash:   txHashMock,
	}
	h.DB.Create(&auditLog)

	c.JSON(http.StatusOK, gin.H{
		"message": "Perangkat berhasil di-reset. Distributor sekarang bisa menggunakan HP baru.",
		"tx_hash": txHashMock,
	})
}

// ListDeviceAuditLogs mengembalikan semua log audit perubahan/reset perangkat
func (h *DeviceHandler) ListDeviceAuditLogs(c *gin.Context) {
	var logs []models.DeviceAuditLog
	if err := h.DB.Preload("Distributor").Preload("Producer").Order("action_at desc").Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil log audit perangkat"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": logs})
}

type PromoteToProducerRequest struct {
	DistributorID string `json:"distributor_id" binding:"required"`
	WalletAddress string `json:"wallet_address" binding:"required"`
	DeviceID      string `json:"device_id" binding:"required"`
}

// PromoteToProducer memindahkan peran Producer ke distributor target (Pertukaran Peran/Role Swap)
func (h *DeviceHandler) PromoteToProducer(c *gin.Context) {
	var req PromoteToProducerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid"})
		return
	}

	// 1. Ambil ID Producer aktif dari JWT token
	activeProducerID, _ := c.Get("user_id")
	activeProdIDStr := activeProducerID.(string)

	var activeProducer models.User
	if err := h.DB.First(&activeProducer, "id = ?", activeProdIDStr).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producer aktif tidak ditemukan"})
		return
	}

	// 2. Verifikasi/Binding Device ID untuk Producer aktif
	if activeProducer.RegisteredDeviceID == nil {
		activeProducer.RegisteredDeviceID = &req.DeviceID
		h.DB.Save(&activeProducer)
		log.Printf("[SECURITY] Device %s berhasil di-bind ke Producer %s (Saat promosi)", req.DeviceID, activeProdIDStr)
	} else if *activeProducer.RegisteredDeviceID != req.DeviceID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: Device ID tidak dikenali (DEVICE_NOT_AUTHORIZED)"})
		return
	}

	// 3. Ambil distributor target
	var distributor models.User
	if err := h.DB.First(&distributor, "id = ?", req.DistributorID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Distributor target tidak ditemukan"})
		return
	}

	if distributor.Role != "DISTRIBUTOR" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pengguna target bukan merupakan distributor"})
		return
	}

	// 4. Validasi Format Wallet Address
	if !common.IsHexAddress(req.WalletAddress) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format alamat wallet tidak valid"})
		return
	}
	walletAddrCommon := common.HexToAddress(req.WalletAddress)

	// 5. Transaksi Blockchain (Blockchain-First)
	txHashMock := "0x" + strings.ReplaceAll(uuid.New().String(), "-", "") + "PROMOTE"
	if h.BCClient != nil && h.BCClient.Contract != nil && h.Config.ServerWalletPrivateKey != "" {
		auth, err := h.BCClient.GetTransactOpts(h.Config.ServerWalletPrivateKey, h.Config.ChainID)
		if err != nil {
			log.Printf("[BLOCKCHAIN ERROR] Gagal inisialisasi transactor: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal inisialisasi transaksi blockchain"})
			return
		}

		// A. Panggil RegisterDistributor on-chain (jika wallet distributor belum terdaftar)
		txReg, errReg := h.BCClient.Contract.RegisterDistributor(auth, distributor.ID, walletAddrCommon)
		if errReg != nil {
			// Jika sudah terdaftar on-chain, abaikan error "already registered" dan lanjutkan
			if !strings.Contains(strings.ToLower(errReg.Error()), "already registered") {
				log.Printf("[BLOCKCHAIN ERROR] Gagal mendaftarkan wallet distributor: %v\n", errReg)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mendaftarkan wallet distributor ke blockchain: " + errReg.Error()})
				return
			}
		} else {
			txHashMock = txReg.Hash().Hex()
			log.Printf("[BLOCKCHAIN] Wallet distributor berhasil didaftarkan di contract. Tx Hash: %s\n", txHashMock)
		}

		log.Printf("[BLOCKCHAIN] Promosi Produsen: Wallet target %s terdaftar secara on-chain.\n", walletAddrCommon.Hex())
	}

	// 6. Eksekusi Pertukaran Peran di SQL Database secara Atomis
	errTx := h.DB.Transaction(func(tx *gorm.DB) error {
		// A. Naikkan kasta Distributor Target menjadi PRODUCER, simpan wallet_address, dan hapus device binding
		walletAddrStr := walletAddrCommon.Hex()
		if err := tx.Model(&distributor).Updates(map[string]interface{}{
			"role":                 "PRODUCER",
			"wallet_address":       &walletAddrStr,
			"registered_device_id": nil,
		}).Error; err != nil {
			return err
		}

		// B. Turunkan kasta Producer Lama menjadi DISTRIBUTOR, dan hapus device binding
		if err := tx.Model(&activeProducer).Updates(map[string]interface{}{
			"role":                 "DISTRIBUTOR",
			"registered_device_id": nil,
		}).Error; err != nil {
			return err
		}

		// C. Simpan log audit ke tabel producer_audit_logs
		auditLog := models.ProducerAuditLog{
			OldProducerID:    activeProdIDStr,
			NewProducerID:    distributor.ID,
			WalletAddress:    walletAddrStr,
			BlockchainTxHash: txHashMock,
		}
		if err := tx.Create(&auditLog).Error; err != nil {
			return err
		}

		return nil
	})

	if errTx != nil {
		log.Printf("[SQL ERROR] Gagal melakukan swap peran di SQL: %v\n", errTx)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui peran di database"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Pemindahan hak kekuasaan Producer berhasil! Peran Anda sekarang diturunkan menjadi DISTRIBUTOR, dan pengguna target naik menjadi PRODUCER.",
		"tx_hash": txHashMock,
	})
}

// ListProducerAuditLogs mengembalikan riwayat serah terima kekuasaan Producer
func (h *DeviceHandler) ListProducerAuditLogs(c *gin.Context) {
	var logs []models.ProducerAuditLog
	if err := h.DB.Preload("OldProducer").Preload("NewProducer").Order("action_at desc").Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil log audit produsen"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": logs})
}
