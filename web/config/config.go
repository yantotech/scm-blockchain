package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// AppConfig menyimpan konfigurasi aplikasi yang diambil dari environment variables
type AppConfig struct {
	Port                   string
	DBUrl                  string
	RPCUrl                 string
	ContractAddress        string
	ChainID                string
	ServerWalletPrivateKey string
	AESSecretKey           string
	JWTSecret              string
	QROutputDir            string
	PythonScriptPath       string
	LogoPath               string
}

// LoadConfig memuat konfigurasi dari file .env
// Fungsi ini berguna agar variabel lingkungan siap digunakan oleh modul lain (DB, Blockchain, dll).
func LoadConfig() *AppConfig {
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: File .env tidak ditemukan, gunakan variabel environment sistem jika ada.")
	}

	return &AppConfig{
		Port:                   getEnv("PORT", "8080"),
		DBUrl:                  getEnv("DB_URL", ""),
		RPCUrl:                 getEnv("RPC_URL", ""),
		ContractAddress:        getEnv("CONTRACT_ADDRESS", ""),
		ChainID:                getEnv("CHAIN_ID", "11155111"),
		ServerWalletPrivateKey: getEnv("SERVER_WALLET_PRIVATE_KEY", ""),
		AESSecretKey:           getEnv("AES_SECRET_KEY", ""),
		JWTSecret:              getEnv("JWT_SECRET", "fallback_secret_jangan_dipakai_di_produksi"),
		QROutputDir:            getEnv("QR_OUTPUT_DIR", "./static/qr/"),
		PythonScriptPath:       getEnv("PYTHON_SCRIPT_PATH", "../python-generator/qr_generator.py"),
		LogoPath:               getEnv("LOGO_PATH", ""),
	}
}

// getEnv adalah helper untuk mengambil nilai dari environment, atau mengembalikan fallback jika kosong.
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
