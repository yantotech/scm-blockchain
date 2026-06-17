package handlers

import (
	"log"
	"net/http"
	"strings"
	"scm-web/blockchain"
	"scm-web/config"
	"scm-web/models"
	"scm-web/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthHandler struct {
	DB       *gorm.DB
	BCClient *blockchain.Client
	Config   *config.AppConfig
}

// BootSync dieksekusi saat server start.
// Memastikan selalu ada akun PRODUCER di database.
func (h *AuthHandler) BootSync() {
	var producer models.User
	result := h.DB.Where("role = ?", "PRODUCER").First(&producer)

	if result.Error == gorm.ErrRecordNotFound {
		// Ambil activeProducer langsung dari Smart Contract jika blockchain aktif
		walletAddress := "0x0000000000000000000000000000000000000000" // Dummy default
		if h.BCClient != nil && h.BCClient.Contract != nil {
			addr, err := h.BCClient.Contract.ActiveProducer(nil)
			if err == nil {
				walletAddress = addr.Hex()
			}
		}

		hashedPassword, _ := utils.HashPassword("admin123") // Password default: admin123

		newProducer := models.User{
			ID:            uuid.New().String(),
			Username:      "admin_producer",
			PasswordHash:  hashedPassword,
			Role:          "PRODUCER",
			WalletAddress: &walletAddress,
		}

		h.DB.Create(&newProducer)
		// log.Println("Sistem BootSync: Akun PRODUCER default berhasil dibuat (admin_producer / admin123)")
	}
}

// LoginRequest merepresentasikan payload JSON dari antarmuka
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	DeviceID string `json:"device_id"` // Opsional saat login
}

// Login memeriksa username & password, jika benar mengembalikan JWT Token
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid"})
		return
	}

	var user models.User
	if err := h.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau password salah"})
		return
	}

	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau password salah"})
		return
	}

	// First-Time Preemptive Device Binding
	if user.RegisteredDeviceID == nil && req.DeviceID != "" {
		deviceIDStr := req.DeviceID
		user.RegisteredDeviceID = &deviceIDStr
		
		// Simpan perubahan ke SQL
		if err := h.DB.Model(&user).Update("registered_device_id", deviceIDStr).Error; err != nil {
			log.Printf("[DATABASE ERROR] Gagal bind device saat login: %v\n", err)
		} else {
			// Panggil updateDistributorDevice() di smart contract secara on-chain jika user adalah DISTRIBUTOR dan blockchain client aktif
			txHashMockBind := "0x" + strings.ReplaceAll(uuid.New().String(), "-", "") + "BIND"
			if user.Role == "DISTRIBUTOR" && h.BCClient != nil && h.BCClient.Contract != nil && h.Config.ServerWalletPrivateKey != "" {
				auth, err := h.BCClient.GetTransactOpts(h.Config.ServerWalletPrivateKey, h.Config.ChainID)
				if err == nil {
					deviceHashBytes := utils.UuidToBytes32(deviceIDStr)
					tx, errTx := h.BCClient.Contract.UpdateDistributorDevice(auth, user.ID, deviceHashBytes)
					if errTx == nil {
						txHashMockBind = tx.Hash().Hex()
						log.Printf("[BLOCKCHAIN] Perangkat distributor berhasil di-bind saat login. Hash: %s\n", txHashMockBind)
					} else {
						log.Printf("[BLOCKCHAIN ERROR] Gagal bind perangkat saat login: %v\n", errTx)
					}
				}
			}

			// Simpan log audit BINDING ke database
			auditLog := models.DeviceAuditLog{
				DistributorID:      user.ID,
				ActionByProducerID: user.ID, // Pengikatan mandiri oleh pengguna saat login pertama kali
				ActionType:         "BINDING",
				NewDeviceID:        &deviceIDStr,
				BlockchainTxHash:   txHashMockBind,
			}
			h.DB.Create(&auditLog)
			log.Printf("[SECURITY] Perangkat %s berhasil di-bind preemptive ke user %s saat login pertama kali.", deviceIDStr, user.Username)
		}
	}

	token, err := utils.GenerateJWT(user.ID, user.Role, h.Config.JWTSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login berhasil",
		"token":   token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}
