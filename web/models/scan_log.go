package models

import (
	"time"
)

// ScanLog memetakan tabel 'scan_logs' di SQL
type ScanLog struct {
	ID               int       `gorm:"primaryKey;autoIncrement" json:"id"`
	ProductID        string    `gorm:"type:varchar(36);not null" json:"product_id"`
	DistributorID    string    `gorm:"type:varchar(36);not null" json:"distributor_id"`
	DeviceID         string    `gorm:"type:varchar(255);not null" json:"device_id"` // Harus cocok dengan RegisteredDeviceID milik distributor
	Latitude         float64   `gorm:"type:decimal(10,8);not null" json:"latitude"`
	Longitude        float64   `gorm:"type:decimal(11,8);not null" json:"longitude"`
	ScanTimestamp    time.Time `gorm:"type:datetime;not null" json:"scan_timestamp"`
	BlockchainTxHash *string   `gorm:"type:varchar(66)" json:"blockchain_tx_hash"` // Bukti validitas scan on-chain
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relasi
	Product     Product `gorm:"foreignKey:ProductID" json:"product"`
	Distributor User    `gorm:"foreignKey:DistributorID" json:"distributor"`
}
