/**
 * api_types.ts
 * 
 * KONVENSI PENTING:
 * Semua parameter ID yang dikirim ke Blockchain (productId, distributorId, producerId)
 * menggunakan tipe data String. HANYA Device ID yang diubah menjadi Bytes32 (Device Hash)
 * untuk mencegah kebocoran ID perangkat secara publik.
 */

// BAGIAN 0: Autentikasi

export interface LoginRequest {
  username: string;
  password_hash: string;          // Hash password dari client
}

export interface LoginResponse {
  success: boolean;
  token: string;                  // JWT Token untuk request selanjutnya
  role: "PRODUCER" | "DISTRIBUTOR";
  user_id: string;
  message: string;
}

// BAGIAN 1A: Registrasi & Data Produk (Khusus PRODUCER)

export interface RegisterProductRequest {
  product_name: string;           // Nama lengkap komoditas. Wajib.
  origin_latitude: number;        // Koordinat lintang lokasi kelahiran produk
  origin_longitude: number;       // Koordinat bujur lokasi kelahiran produk
  producer_id: string;            // UUID produsen terdaftar (users.id)
  producer_signature: string;     // Tanda tangan digital base64 ECDSA
}

export interface RegisterProductResponse {
  success: boolean;
  product_id: string;             // UUID produk baru
  blockchain_tx_hash: string;     // 66 karakter hex (0x + 64 hex)
  qr_download_url: string;        // URL PNG QR Code untuk diunduh Frontend
  registered_at: string;          // ISO 8601 UTC
  message: string;
}

export interface ProductListResponse {
  success: boolean;
  data: Array<{
    id: string;
    product_name: string;
    registered_at: string;
    qr_download_url: string;
  }>;
}

// BAGIAN 1B: Pemindaian Lapangan (Khusus DISTRIBUTOR)

export interface GPSData {
  latitude: number;               // Presisi 8 desimal
  longitude: number;              // Presisi 8 desimal
}

export interface RecordScanRequest {
  qr_payload: string;             // Isi terenkripsi QR Code (raw string)
  device_id: string;              // Hardware ID perangkat distributor (harus match dengan registered_device_id)
  distributor_token: string;      // JWT sesi aktif distributor
  gps: GPSData;
  // scan_timestamp hanya untuk pencatatan di database SQL.
  // Backend juga akan mengirimkan timestamp ini ke Blockchain untuk konsistensi waktu.
  scan_timestamp: number;         // Unix epoch MILLISECOND saat pemindaian
}

export interface RecordScanResponse {
  success: boolean;
  product_id: string;             // UUID produk hasil dekripsi QR
  product_name: string;           // Untuk konfirmasi ke petugas di UI
  blockchain_tx_hash: string;     // Hash dari transaksi updateLocation di blockchain
  scan_id: string;                // ID log pemindaian di database lokal
  message: string;
}

// BAGIAN 1C: Manajemen Keamanan (Khusus PRODUCER)

export interface ResetDeviceRequest {
  distributor_id: string;         // ID Distributor yang akan di-reset perangkatnya
  producer_token: string;         // JWT sesi aktif produsen
  reason: string;                 // Alasan reset (contoh: "HP hilang")
}

export interface ResetDeviceResponse {
  success: boolean;
  blockchain_tx_hash: string;     // Bukti reset di blockchain
  message: string;
}

export interface CreateDistributorRequest {
  username: string;
  password_hash: string;          // Password yang akan diset untuk distributor
  producer_token: string;         // JWT sesi aktif produsen
}

export interface CreateDistributorResponse {
  success: boolean;
  distributor_id: string;
  message: string;
}

export interface TransferProducerRequest {
  new_producer_wallet: string;    // Alamat wallet produsen yang baru
  producer_token: string;         // JWT sesi aktif produsen lama
}

export interface TransferProducerResponse {
  success: boolean;
  blockchain_tx_hash: string;     // Bukti transfer di blockchain
  message: string;
}

export interface DistributorListResponse {
  success: boolean;
  data: Array<{
    id: string;
    username: string;
    registered_device_id: string | null;
  }>;
}

// ERROR RESPONSE

export interface ErrorResponse {
  success: false;
  error_code: string;             // Contoh: "DEVICE_NOT_AUTHORIZED", "INVALID_SIGNATURE"
  message: string;
}

// BLOCKCHAIN: Tipe Data dari Smart Contract
// Digunakan oleh Frontend saat membaca langsung dari blockchain via Ethers.js

export interface LocationRecord {
  latitude: bigint;               // int256 — bagi 1e8 untuk dapat float GPS
  longitude: bigint;              // int256 — bagi 1e8 untuk dapat float GPS
  timestamp: bigint;              // uint256 Unix epoch dalam DETIK (dikirim dari backend)
  distributorId: string;          // string UUID
  deviceHash: string;             // bytes32 hex string
}

export interface ProductInfo {
  productName: string;            // string
  producerId: string;             // string UUID
  registeredAt: bigint;           // uint256 Unix timestamp
}
