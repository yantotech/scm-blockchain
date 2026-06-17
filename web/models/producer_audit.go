package models

import (
	"time"
)

// ProducerAuditLog memetakan tabel 'producer_audit_logs' di SQL
type ProducerAuditLog struct {
	ID                 int       `gorm:"primaryKey;autoIncrement" json:"id"`
	OldProducerID      string    `gorm:"type:varchar(36);not null" json:"old_producer_id"`
	NewProducerID      string    `gorm:"type:varchar(36);not null" json:"new_producer_id"`
	WalletAddress      string    `gorm:"type:varchar(42);not null" json:"wallet_address"`
	BlockchainTxHash   string    `gorm:"type:varchar(66);not null" json:"blockchain_tx_hash"`
	ActionAt           time.Time `gorm:"autoCreateTime" json:"action_at"`

	// Relasi
	OldProducer User `gorm:"foreignKey:OldProducerID" json:"old_producer"`
	NewProducer User `gorm:"foreignKey:NewProducerID" json:"new_producer"`
}
