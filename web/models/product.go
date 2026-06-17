package models

import (
	"time"
)

// Product memetakan tabel 'products' di SQL
type Product struct {
	ID                string    `gorm:"type:varchar(36);primaryKey" json:"id"`
	ProductName       string    `gorm:"type:varchar(255);not null" json:"product_name"`
	OriginLatitude    float64   `gorm:"type:decimal(10,8);not null" json:"origin_latitude"`
	OriginLongitude   float64   `gorm:"type:decimal(11,8);not null" json:"origin_longitude"`
	ProducerID        string    `gorm:"type:varchar(36);not null" json:"producer_id"`
	ProducerSignature string    `gorm:"type:text;not null" json:"producer_signature"`
	BlockchainTxHash  *string   `gorm:"type:varchar(66)" json:"blockchain_tx_hash"`
	QRDownloadURL     *string   `gorm:"type:text" json:"qr_download_url"`
	RegisteredAt      time.Time `gorm:"autoCreateTime" json:"registered_at"`

	// Relasi
	Producer User `gorm:"foreignKey:ProducerID" json:"producer"`
}
