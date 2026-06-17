# SCM Blockchain - Python QR Generator

Modul ini bertanggung jawab untuk menghasilkan gambar QR Code yang aman untuk sistem SCM Blockchain. Skrip ini dipanggil secara otomatis oleh server Web (Golang) setiap kali ada registrasi produk baru oleh Producer.

---

## Prasyarat

- Python 3.9+
- Library yang ada di `requirements.txt`

---

## Instalasi

```bash
cd python-generator
pip install -r requirements.txt
```

---

## Mekanisme Kerja

Skrip `qr_generator.py` menerima argumen CLI yang telah disepakati dengan server Web.

```bash
python qr_generator.py \
  --product-id "123e4567-e89b-12d3-a456-426614174000" \
  --encrypted-payload "ENCRYPTED_AES_GCM_HEX_STRING" \
  --output-dir "../web/static/qr/" \
  --logo-path "" \
  --error-correction H \
  --resolution 1200
```

### Penjelasan Argumen:
- `--product-id` (Wajib): UUID dari produk. Digunakan sebagai nama file keluaran (`<UUID>.png`).
- `--encrypted-payload` (Wajib): String payload yang sudah dienkripsi oleh server Web menggunakan AES-256-GCM.
- `--output-dir` (Wajib): Direktori tujuan penyimpanan QR Code. Skrip akan membuat foldernya jika belum ada.
- `--logo-path` (Opsional): Path ke gambar logo. Jika kosong, QR dibuat tanpa logo.
- `--error-correction` (Opsional): Tingkat perbaikan kesalahan QR (L, M, Q, H).
- `--resolution` (Opsional): Dimensi gambar akhir dalam piksel.

---

## Integrasi dengan Server Web

Skrip ini berkomunikasi dengan server Web melalui *Standard Output* (stdout). Server Web **bergantung** pada format output berikut untuk mengetahui status pembuatan file.

**Jika Berhasil:**
```text
STATUS:SUCCESS
FILE:../web/static/qr/123e4567-e89b-12d3-a456-426614174000.png
```

**Jika Gagal:**
```text
STATUS:ERROR
ERROR_MSG:Detail pesan error...
```
*(Catatan: Pesan error dicetak di stderr, sedangkan `STATUS:ERROR` di stdout).*
