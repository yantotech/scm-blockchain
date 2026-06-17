package models

import (
	"time"
)

// DeviceAuditLog memetakan tabel 'device_audit_logs' di SQL
type DeviceAuditLog struct {
	ID                  int       `gorm:"primaryKey;autoIncrement" json:"id"`
	DistributorID       string    `gorm:"type:varchar(36);not null" json:"distributor_id"`
	ActionByProducerID  string    `gorm:"type:varchar(36);not null" json:"action_by_producer_id"` // Hanya Producer yang bisa melakukan ini
	ActionType          string    `gorm:"type:enum('BINDING', 'RESET', 'CHANGE');not null" json:"action_type"`
	OldDeviceID         *string   `gorm:"type:varchar(255)" json:"old_device_id"`
	NewDeviceID         *string   `gorm:"type:varchar(255)" json:"new_device_id"`
	BlockchainTxHash    string    `gorm:"type:varchar(66);not null" json:"blockchain_tx_hash"` // Bukti transaksi transparan
	ActionAt            time.Time `gorm:"autoCreateTime" json:"action_at"`

	// Relasi
	Distributor User `gorm:"foreignKey:DistributorID" json:"distributor"`
	Producer    User `gorm:"foreignKey:ActionByProducerID" json:"producer"`
}
