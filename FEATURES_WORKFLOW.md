# Panduan Fitur Pengguna & Alur Teknis (SCM Blockchain)

Secara garis besar, sistem memiliki 3 jenis peran: **Produsen (Producer)**, **Distributor**, dan **Konsumen (Publik)**.

---

## 1. PRODUSEN (Producer)
- entitas tertinggi
- mendaftarkan barang pertama kali ke dalam sistem 
- mengatur siapa saja distributor yang sah (reset device sama ).

### A. Registrasi Produk Baru & Cetak QR
- **Fungsi:** Menambahkan komoditas/produk baru ke dalam ekosistem SCM beserta lokasi asal lahirnya produk tersebut.
- **Alur Teknis:**
  > **Lacak File & Pemicu:** Pintu masuk utama adalah API `POST /api/v1/products/register` yang ditangani oleh fungsi `RegisterProduct()` di file `web/handlers/product_handler.go`.

  1. **Validasi Perangkat (Security):** Backend memastikan bahwa perangkat (Device ID) yang digunakan Produsen dikenali dan sah (Dieksekusi di `product_handler.go`).
  2. **Blockchain-First (API: `POST /api/v1/products/register`):** Backend Golang memanggil fungsi `registerProduct` ke Smart Contract (Pemicu: Panggilan RPC dari Golang ke fungsi `registerProduct` di `SCMContract.sol`). 
     * **Data yang disimpan ke Blockchain:** `productId` (UUID String), `productName` (String), `producerId` (UUID String), `originLat` (Latitude * 1e8), dan `originLon` (Longitude * 1e8).
  3. **Penyimpanan SQL:** Setelah mendapatkan bukti *Tx Hash* dari Blockchain, data disimpan ke database relasional (SQL) lokal (Eksekusi fungsi DB di `product_handler.go`).
  4. **Enkripsi QR (AES-256):** Backend mengenkripsi ID Produk dan Tx Hash (Memicu `utils.EncryptAES256GCM`), lalu memanggil *Python Generator* (Pemicu: `exec.Command` di Golang).
  5. **Pembuatan QR:** Skrip Python menghasilkan gambar QR Code (`.png`) berisikan payload yang dienkripsi tadi, yang kemudian diunduh oleh Produsen untuk ditempel pada fisik barang (Dieksekusi di file `python-generator/qr_generator.py` pada fungsi `generate_qr()`).

### B. Manajemen Distributor
- **Fungsi:** Produsen dapat membuatkan akun login untuk para distributor di lapangan, serta melakukan pemutusan (reset) perangkat distributor jika perangkat tersebut hilang atau dicuri.
- **Alur Teknis Pembuatan Akun:** Produsen memanggil API Backend untuk mendaftarkan kredensial (username/password) distributor baru ke dalam database SQL.
  > **Lacak File:** API `POST /api/v1/users/create` memicu fungsi `CreateDistributor()` di file `web/handlers/device_handler.go`.
- **Alur Teknis Reset Perangkat:** Backend menghapus ikatan *Device ID* milik distributor dari SQL dan mengirim transaksi on-chain untuk mengosongkan hash perangkat di Smart Contract (fungsi `updateDistributorDevice`), sehingga perangkat lama tidak lagi bisa digunakan.
  > **Lacak File:** API `POST /api/v1/devices/reset` memicu fungsi `ResetDevice()` di file `web/handlers/device_handler.go`, yang kemudian memanggil fungsi on-chain `updateDistributorDevice` pada `SCMContract.sol`.
  * **Data yang disimpan ke Blockchain:** `distributorId` (UUID String) dan `newDeviceHash` (di-set menjadi kosong/nol).

---

## 2. DISTRIBUTOR
Distributor adalah pihak yang memindahkan barang dari satu titik ke titik lain. Tugas utama mereka adalah memperbarui lokasi barang secara *real-time*.

### A. Login & Device Binding (Pengikatan Perangkat)
- **Fungsi:** Mengamankan akun agar hanya bisa memindai dari *satu* perangkat fisik (HP) yang sah.
- **Alur Teknis:** 
  > **Lacak File:** Logika pengikatan (binding) pertama kali ini terjadi di file `web/handlers/scan_handler.go` saat fungsi `RecordScan()` mendeteksi perangkat kosong di database.

  1. Saat Distributor login/memindai untuk **pertama kalinya**, aplikasi membaca ID unik dari perangkat tersebut (Device ID).
  2. Backend Golang mengikat Device ID tersebut ke akun distributor di database SQL.
  3. **On-Chain Binding:** Backend menghitung *Keccak256 Hash* dari Device ID tersebut dan mengirimkannya ke Blockchain (fungsi `updateDistributorDevice` pada `SCMContract.sol`). Selain itu, alamat wallet distributor diregistrasikan via `registerDistributor`. Mulai saat ini, Blockchain mengenali HP distributor tersebut.
     * **Data yang disimpan ke Blockchain:** `distributorId` (UUID String), `distributorAddress` (alamat wallet), dan `newDeviceHash` (Bytes32).

### B. Scan QR Code & Update Lokasi (Tracking)
- **Fungsi:** Memperbarui titik lokasi GPS dari sebuah barang yang sedang dikirim.
- **Alur Teknis:**
  > **Lacak File & Pemicu:** API `POST /api/v1/scans/record` dieksekusi oleh fungsi `RecordScan()` di `web/handlers/scan_handler.go`.

  1. **Pemindaian:** Kamera HP distributor memindai QR, lalu mengirim payload terenkripsi beserta koordinat GPS ke Backend Golang.
  2. **Dekripsi:** Backend membuka enkripsi QR menggunakan *AES-256 Secret Key* untuk mendapatkan ID Produk asli (Memanggil fungsi `utils.DecryptAES256GCM`).
  3. **Verifikasi Perangkat Lapis 1:** Backend mengecek apakah Device ID pengirim sama dengan yang ada di database (`scan_handler.go`).
  4. **Eksekusi Blockchain (API: `POST /api/v1/scans/record`):** Backend mengirim transaksi `updateLocation` ke Smart Contract (Memicu panggilan on-chain `updateLocation` di `SCMContract.sol`).
  5. **Validasi On-Chain (Kritis):** Smart Contract menolak transaksi (REVERT) jika *Device Hash* yang dikirim tidak cocok dengan yang terdaftar. Jika cocok, lokasi GPS dan *Timestamp* dari backend disimpan secara permanen di Blockchain.
     * **Data yang disimpan ke Blockchain:** `productId` (UUID String), `latitude` (int256), `longitude` (int256), `timestamp` (Waktu dari Backend), `distributorId` (UUID String), dan `deviceHash` (Bytes32 hasil verifikasi).
  6. **Simpan Log:** Jika sukses, histori scan juga dicatat di SQL lokal (`scan_handler.go`) untuk keperluan *Dashboard* analitik.

---

## 3. KONSUMEN (Publik)
Konsumen adalah pengguna akhir atau masyarakat umum yang ingin memverifikasi keaslian dan melacak riwayat perjalanan produk yang mereka beli.

### A. Cek Riwayat Produk (Public Timeline)
- **Fungsi:** Melihat kapan dan di mana saja produk tersebut pernah dipindai (lokasi lahir hingga lokasi terakhir).
- **Alur Teknis (Decentralized Read):**
  > **Lacak File:** Halaman utama diakses melalui `GET /timeline` yang memuat file antarmuka `web/public/timeline.html`.

  1. Konsumen memindai QR Code produk.
  2. Halaman antarmuka (Timeline UI) dibangun murni menggunakan HTML/JS murni (Vanilla).
  3. **Bypass Backend:** Browser konsumen langsung terhubung ke *RPC Node Blockchain* (tanpa memanggil API web Golang). Skrip `Ethers.js` berada di dalam file `web/public/timeline.html`.
  4. **Read Data Blockchain:** Browser mengeksekusi fungsi Read-Only `getProductHistory(productId)` langsung dari Smart Contract (Pemicu: Panggilan RPC *frontend* ke `SCMContract.sol`).
     * **Data yang ditarik dari Blockchain:** `productName`, `producerId`, `originLat/Lon`, array dari titik-titik `latitude/longitude` selama perjalanan, `timestamp` masing-masing titik, dan daftar `distributorId` yang membawa barang.
  5. Data riwayat kordinat GPS dan waktu (*timestamp*) dikonversi lalu ditampilkan ke atas peta interaktif. 
  6. *Pendekatan ini menjamin bahwa data yang dilihat oleh konsumen tidak dimodifikasi oleh Backend/Admin, memastikan transparansi 100%.*
