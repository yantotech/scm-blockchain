# SCM Blockchain (Supply Chain Management)

## Deskripsi Sistem
Sistem Supply Chain Management (SCM) berbasis Blockchain ini adalah solusi digital terpadu untuk melacak dan memverifikasi perjalanan sebuah produk (komoditas) dari tangan produsen hingga ke konsumen akhir. Sistem ini menggabungkan teknologi Web konvensional dengan desentralisasi *Smart Contract* untuk menjamin bahwa data riwayat produk tidak dapat diubah, dipalsukan, atau dimanipulasi oleh pihak mana pun setelah dicatat.

## Tujuan Sistem
Tujuan utama dari pengembangan sistem SCM Blockchain ini adalah:
1. **Transparansi Penuh**: Memberikan akses langsung kepada konsumen untuk melihat riwayat lengkap perjalanan produk, mulai dari lokasi asal (lahir) hingga titik distribusi terakhir, cukup dengan memindai QR Code.
2. **Keamanan & Anti-Pemalsuan (Device Binding)**: Mencegah oknum melakukan pemalsuan data lokasi dengan mengikat identitas perangkat fisik (HP) distributor secara *on-chain*. Hanya perangkat yang terdaftar resmi yang diizinkan menambahkan riwayat lokasi produk.
3. **Integritas Data**: Menggunakan Blockchain sebagai sumber kebenaran utama (*Single Source of Truth*) di mana setiap transaksi pencatatan bersifat permanen (*Immutable*).
4. **Desentralisasi Akses**: Memungkinkan publik untuk membaca data langsung dari *RPC Node* Blockchain tanpa harus bergantung pada API server sentral (*Bypass Backend*), sehingga mencegah manipulasi sepihak dari pemilik server.

## Arsitektur & Struktur Folder

Sistem ini dirancang secara *modular* agar aman dan dikelompokkan ke dalam beberapa komponen utama: Server Golang, Antarmuka Publik (HTML/JS), Integrasi Blockchain (Solidity), dan Skrip Enkripsi (Python).

```text
scm-blockchain/
├── README.md                       → Dokumentasi utama tentang sistem dan struktur
├── FEATURES_WORKFLOW.md            → Dokumentasi tentang alur kerja dan fitur pengguna
├── SCMContract.sol                 → Skrip Smart Contract utama yang di-deploy ke Blockchain
├── api_types.ts                    → Definisi tipe data API untuk sinkronisasi Frontend & Backend
├── database.sql                    → Skema tabel untuk database relasional (sebagai backup & log internal)
│
├── python-generator/               → Pekerja Eksternal (Python)
│   ├── qr_generator.py             → Skrip pembuat QR Code fisik berisikan payload terenkripsi AES-256
│   └── requirements.txt            → Dependensi Python
│
└── web/                            → Server Web Utama (Golang)
    ├── main.go                     → Entry point aplikasi, inisialisasi server & router
    ├── .env                        → Konfigurasi environment (Kredensial DB, RPC Node, Secret Keys)
    ├── blockchain/                 → Modul penghubung antara Golang dengan Ethereum Client
    ├── config/                     → Pemroses konfigurasi database
    ├── handlers/                   → Logika bisnis utama (Autentikasi, Produk, Scan QR, Manajemen Perangkat)
    ├── middleware/                 → Lapisan keamanan API (Validasi token JWT & Hak Akses)
    ├── models/                     → Kerangka data SQL (User, Product, ScanLog, AuditLogs)
    ├── public/                     → Folder antarmuka web (HTML, CSS, Vanilla JS) untuk pengguna
    ├── static/                     → Tempat penyimpanan file statis (seperti gambar QR Code hasil *generate*)
    └── utils/                      → Fungsi bantuan keamanan (Enkripsi AES-256, Hashing Keccak256, Bcrypt)
```

## Panduan Alur Kerja
Untuk memahami bagaimana interaksi yang terjadi di dalam sistem ini, siapa saja peran (*actor*) yang terlibat, serta bagaimana proses operasional pendaftaran produk hingga pemindaian lapangan dilakukan, silakan baca secara detail pada dokumen berikut:

👉 **[Buka FEATURES_WORKFLOW.md](./FEATURES_WORKFLOW.md)**
