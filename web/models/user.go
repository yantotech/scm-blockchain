package models

import (
	"time"
)

// User memetakan tabel 'users' di SQL
type User struct {
	ID                 string    `gorm:"type:varchar(36);primaryKey" json:"id"`
	Username           string    `gorm:"type:varchar(100);unique;not null" json:"username"`
	PasswordHash       string    `gorm:"type:varchar(255);not null" json:"-"` // "-" agar password tidak ikut ke-encode di JSON response
	Role               string    `gorm:"type:enum('PRODUCER', 'DISTRIBUTOR');not null" json:"role"`
	WalletAddress      *string   `gorm:"type:varchar(42);unique" json:"wallet_address"` // Pointer agar bisa NULL
	RegisteredDeviceID *string   `gorm:"type:varchar(255)" json:"registered_device_id"` // Pointer agar bisa NULL sebelum binding pertama
	CreatedAt          time.Time `gorm:"autoCreateTime" json:"created_at"`
}
