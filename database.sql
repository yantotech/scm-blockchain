-- database.sql
-- Skema Database SQL SCM Blockchain (Versi Prototipe dengan Keamanan Tinggi)

-- 1. Tabel Pengguna (Membedakan Produsen & Distributor)
CREATE TABLE users (
    id VARCHAR(36) PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role ENUM('PRODUCER', 'DISTRIBUTOR') NOT NULL,
    
    -- Alamat wallet blockchain (Penting untuk otorisasi di Smart Contract)
    wallet_address VARCHAR(42) UNIQUE, 
    
    -- Device Binding: Hanya diisi setelah login pertama
    -- Jika NULL, berarti akun sedang menunggu binding di device baru
    registered_device_id VARCHAR(255), 
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- 2. Tabel Produk
CREATE TABLE products (
    id VARCHAR(36) PRIMARY KEY,
    product_name VARCHAR(255) NOT NULL,
    origin_latitude DECIMAL(10, 8) NOT NULL,
    origin_longitude DECIMAL(10, 8) NOT NULL,
    
    producer_id VARCHAR(36) NOT NULL,
    producer_signature TEXT NOT NULL,
    
    blockchain_tx_hash VARCHAR(66),
    qr_download_url TEXT,
    
    registered_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (producer_id) REFERENCES users(id)
) ENGINE=InnoDB;

-- 3. Tabel Log Pemindaian (Setiap baris ini punya padanan di Blockchain)
CREATE TABLE scan_logs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    product_id VARCHAR(36) NOT NULL,
    distributor_id VARCHAR(36) NOT NULL,
    
    -- Device ID saat scan (Harus cocok dengan registered_device_id di tabel users)
    device_id VARCHAR(255) NOT NULL,
    
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(10, 8) NOT NULL,
    
    scan_timestamp DATETIME NOT NULL,
    
    -- Hash transaksi blockchain untuk bukti validitas scan
    blockchain_tx_hash VARCHAR(66), 
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (product_id) REFERENCES products(id),
    FOREIGN KEY (distributor_id) REFERENCES users(id)
) ENGINE=InnoDB;

-- 4. Tabel Log Audit Keamanan (Sinkron dengan Log Blockchain)
-- Mencatat setiap kali Produsen menghapus/mengganti device distributor
CREATE TABLE device_audit_logs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    distributor_id VARCHAR(36) NOT NULL,
    action_by_producer_id VARCHAR(36) NOT NULL, -- Hanya Producer yang bisa melakukan ini
    
    action_type ENUM('BINDING', 'RESET', 'CHANGE') NOT NULL,
    old_device_id VARCHAR(255),
    new_device_id VARCHAR(255),
    
    -- Bukti transaksi di blockchain untuk transparansi total
    blockchain_tx_hash VARCHAR(66) NOT NULL,
    
    action_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (distributor_id) REFERENCES users(id),
    FOREIGN KEY (action_by_producer_id) REFERENCES users(id)
) ENGINE=InnoDB;

-- 5. Tabel Log Audit Produsen (Promosi Jabatan / Swap Peran)
-- Mencatat setiap kali Produsen memindahkan kekuasaan ke Distributor target
CREATE TABLE producer_audit_logs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    old_producer_id VARCHAR(36) NOT NULL,
    new_producer_id VARCHAR(36) NOT NULL,
    wallet_address VARCHAR(42) NOT NULL,
    blockchain_tx_hash VARCHAR(66) NOT NULL,
    action_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (old_producer_id) REFERENCES users(id),
    FOREIGN KEY (new_producer_id) REFERENCES users(id)
) ENGINE=InnoDB;
