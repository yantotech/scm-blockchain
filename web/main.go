package main

import (
	"log"
	"scm-web/blockchain"
	"scm-web/config"
	"scm-web/handlers"
	"scm-web/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Muat Konfigurasi dari .env
	cfg := config.LoadConfig()

	// 2. Inisialisasi Database
	db := config.InitDB(cfg.DBUrl)
	log.Println("Database terhubung.", db)

	// Perbaiki tipe data GPS di MySQL jika koordinat longitude > 99 (seperti di Indonesia)
	db.Exec("ALTER TABLE products MODIFY COLUMN origin_longitude DECIMAL(11,8) NOT NULL")
	db.Exec("ALTER TABLE products MODIFY COLUMN origin_latitude DECIMAL(10,8) NOT NULL")
	db.Exec("ALTER TABLE scan_logs MODIFY COLUMN longitude DECIMAL(11,8) NOT NULL")
	db.Exec("ALTER TABLE scan_logs MODIFY COLUMN latitude DECIMAL(10,8) NOT NULL")

	// 3. Inisialisasi Blockchain Client (Container Mode)
	bcClient, err := blockchain.NewClient(cfg.RPCUrl, cfg.ContractAddress)
	if err != nil {
		log.Fatalf("Gagal inisialisasi blockchain client: %v", err)
	}
	log.Println("Blockchain Client siap.", bcClient)

	// 4. Inisialisasi Handlers & BootSync
	authHandler := handlers.AuthHandler{
		DB:       db,
		BCClient: bcClient,
		Config:   cfg,
	}
	authHandler.BootSync() // Pastikan ada admin saat server nyala
	log.Println("BootSync selesai: Akun Producer dicek/dibuat.")

	productHandler := handlers.ProductHandler{
		DB:       db,
		BCClient: bcClient,
		Config:   cfg,
	}

	scanHandler := handlers.ScanHandler{
		DB:       db,
		BCClient: bcClient,
		Config:   cfg,
	}

	deviceHandler := handlers.DeviceHandler{
		DB:       db,
		BCClient: bcClient,
		Config:   cfg,
	}

	// 5. Setup Router menggunakan Gin
	r := gin.Default()

	// Sajikan file aset antarmuka (CSS, JS) dari folder ./public
	r.Static("/assets", "./public")

	// Sajikan halaman HTML secara individual dengan URL yang bersih
	r.StaticFile("/",          "./public/dashboard.html")
	r.StaticFile("/login",     "./public/login.html")
	r.StaticFile("/dashboard", "./public/dashboard.html")
	r.StaticFile("/register",  "./public/register.html")
	r.StaticFile("/scan",      "./public/scan.html")
	r.StaticFile("/timeline",  "./public/timeline.html")
	r.StaticFile("/users",     "./public/users.html")

	// Sajikan file QR Code yang dihasilkan oleh Python Generator
	r.Static("/static/qr", cfg.QROutputDir)

	// Endpoint API — dipanggil oleh halaman Frontend di ./public
	api := r.Group("/api/v1")
	{
		// Modul Auth
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
		}

		// API Publik
		publicAPI := api.Group("/public")
		{
			publicAPI.POST("/decode-qr", scanHandler.PublicDecodeQR)
			publicAPI.GET("/dashboard/stats", productHandler.GetDashboardStats)
			publicAPI.GET("/products", productHandler.ListProducts)
			publicAPI.GET("/products/:id", productHandler.GetProductDetails)
			publicAPI.GET("/distributors", deviceHandler.ListDistributors)
			publicAPI.GET("/devices/logs", deviceHandler.ListDeviceAuditLogs)
			publicAPI.GET("/producers/logs", deviceHandler.ListProducerAuditLogs)
		}

		// Mulai dari sini ke bawah, semua endpoint DILINDUNGI oleh token JWT
		protected := api.Group("/")
		protected.Use(middleware.RequireAuth(cfg))

		// Modul Produk
		products := protected.Group("/products")
		{
			// Endpoint register ini mengimplementasikan alur "Blockchain-First"
			// Hanya Producer yang boleh akses
			products.POST("/register", middleware.RequireRole("PRODUCER"), productHandler.RegisterProduct)
			products.GET("/", productHandler.ListProducts)
		}

		// Modul Pemindaian (Scan)
		scans := protected.Group("/scans")
		{
			// Endpoint record ini akan memverifikasi hash perangkat di smart contract.
			// Hanya Distributor yang boleh akses
			scans.POST("/record", middleware.RequireRole("DISTRIBUTOR"), scanHandler.RecordScan)
		}

		// Modul Perangkat & Pengguna (Hanya untuk Producer)
		users := protected.Group("/users")
		users.Use(middleware.RequireRole("PRODUCER"))
		{
			users.POST("/create", deviceHandler.CreateDistributor)
			users.GET("/distributors", deviceHandler.ListDistributors)
		}

		devices := protected.Group("/devices")
		devices.Use(middleware.RequireRole("PRODUCER"))
		{
			devices.POST("/reset", deviceHandler.ResetDevice)
			devices.POST("/promote-to-producer", deviceHandler.PromoteToProducer)
		}

	}

	// 6. Jalankan Server
	log.Printf("Server mulai berjalan di port %s...\n", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
