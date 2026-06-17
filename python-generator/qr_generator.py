import argparse
import sys
import os
import qrcode
from PIL import Image

def generate_qr(product_id, payload, output_dir, logo_path, error_correction, resolution):
    try:
        # Mapping Error Correction Level
        ec_mapping = {
            'L': qrcode.constants.ERROR_CORRECT_L,
            'M': qrcode.constants.ERROR_CORRECT_M,
            'Q': qrcode.constants.ERROR_CORRECT_Q,
            'H': qrcode.constants.ERROR_CORRECT_H
        }
        
        ec_level = ec_mapping.get(error_correction.upper(), qrcode.constants.ERROR_CORRECT_H)
        
        # Konfigurasi Object QRCode
        # Box size di-set cukup besar agar resolusi default bagus, 
        # namun nantinya akan di-resize jika ada resolusi spesifik.
        qr = qrcode.QRCode(
            version=None, # auto-size bergantung pada panjang payload
            error_correction=ec_level,
            box_size=20, 
            border=4,
        )
        
        qr.add_data(payload)
        qr.make(fit=True)

        # Generate QR base image (RGB format support untuk Paste dengan Mask RGBA)
        img = qr.make_image(fill_color="black", back_color="white").convert('RGB')

        # Jika logo disediakan dan ada
        if logo_path and os.path.exists(logo_path):
            try:
                # Buka logo dan pastikan mendukung transparansi (RGBA)
                logo = Image.open(logo_path).convert("RGBA")
                
                # Sesuaikan rasio logo (maksimal 25% dari dimensi QR)
                # agar error correction 'H' (30%) bisa mengcover area yang tertutup
                logo_max_size = int(img.size[0] / 3.5)
                
                # Resize logo dengan kualitas tinggi (LANCZOS)
                logo.thumbnail((logo_max_size, logo_max_size), Image.Resampling.LANCZOS)
                
                # Hitung posisi paste (tepat di tengah)
                box = (
                    (img.size[0] - logo.size[0]) // 2,
                    (img.size[1] - logo.size[1]) // 2
                )
                
                # Tempelkan logo. Parameter ketiga adalah mask (menggunakan logo itu sendiri)
                # sehingga bagian transparan dari logo tidak menutupi QR code
                img.paste(logo, box, logo) 
                
            except Exception as e:
                # Fallback, lanjutkan tanpa logo jika terjadi error pemrosesan
                pass

        # Pastikan direktori output tersedia
        os.makedirs(output_dir, exist_ok=True)
        
        # Resize image sesuai permintaan (misal: 1200px)
        if resolution:
            try:
                res_int = int(resolution)
                img = img.resize((res_int, res_int), Image.Resampling.NEAREST)
            except ValueError:
                pass # Abaikan resolusi jika bukan angka

        # Simpan file PNG
        filename = f"{product_id}.png"
        filepath = os.path.join(output_dir, filename)
        img.save(filepath)

        # PRINT HASIL (Sangat penting karena Backend Golang membaca stdout ini)
        print("STATUS:SUCCESS")
        print(f"FILE:{filepath}")
        
    except Exception as e:
        print("STATUS:ERROR")
        print(f"ERROR_MSG:{str(e)}", file=sys.stderr)
        sys.exit(1)

def main():
    parser = argparse.ArgumentParser(description="Generate QR Code terenkripsi untuk SCM Blockchain")
    
    # Parameter yang diwajibkan oleh Golang Backend
    parser.add_argument("--product-id", required=True, help="ID Produk (UUID)")
    parser.add_argument("--encrypted-payload", required=True, help="Payload terenkripsi AES-256-GCM")
    parser.add_argument("--output-dir", required=True, help="Direktori output (.png)")
    
    # Parameter opsional yang dikirim oleh Golang Backend
    parser.add_argument("--logo-path", required=False, default="", help="Path file logo (contoh: ./logo.png)")
    parser.add_argument("--error-correction", required=False, default="H", choices=['L', 'M', 'Q', 'H'], help="Tingkat error correction QR")
    parser.add_argument("--resolution", required=False, default="1200", help="Ukuran resolusi gambar keluaran (px)")
    
    args = parser.parse_args()
    
    generate_qr(
        product_id=args.product_id,
        payload=args.encrypted_payload,
        output_dir=args.output_dir,
        logo_path=args.logo_path,
        error_correction=args.error_correction,
        resolution=args.resolution
    )

if __name__ == "__main__":
    main()
