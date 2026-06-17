package config

import (
	"log"
	"scm-web/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// InitDB menginisialisasi koneksi ke database MySQL menggunakan GORM
// Jika koneksi gagal, aplikasi akan berhenti.
func InitDB(dsn string) *gorm.DB {
	if dsn == "" {
		log.Fatal("DB_URL belum dikonfigurasi di file .env")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}

	log.Println("Berhasil terhubung ke database MySQL.")

	// Auto-Migrate semua tabel ke database MySQL
	err = db.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.ScanLog{},
		&models.DeviceAuditLog{},
		&models.ProducerAuditLog{},
	)
	if err != nil {
		log.Printf("[DATABASE WARN] Gagal melakukan AutoMigrate: %v\n", err)
	}

	return db
}
