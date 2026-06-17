package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
)

// EncryptAES256GCM mengenkripsi plaintext menjadi ciphertext menggunakan AES-256-GCM
// Kunci rahasia (secretKeyHex) harus sama persis dengan yang ada di script Python (QR Generator).
// Proses ini memastikan data di dalam QR code aman dan tidak bisa dibaca/dimanipulasi tanpa kunci.
func EncryptAES256GCM(plaintext string, secretKeyHex string) (string, error) {
	key, err := hex.DecodeString(secretKeyHex)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	// Buat nonce unik setiap kali enkripsi dilakukan
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Enkripsi dan tempelkan nonce di bagian depan agar bisa didekripsi nanti
	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return hex.EncodeToString(ciphertext), nil
}

// DecryptAES256GCM mendekripsi payload QR dari Frontend.
// Fungsi ini dipanggil saat Distributor melakukan pemindaian (Scan QR).
func DecryptAES256GCM(ciphertextHex string, secretKeyHex string) (string, error) {
	key, err := hex.DecodeString(secretKeyHex)
	if err != nil {
		return "", err
	}

	enc, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	if len(enc) < nonceSize {
		return "", errors.New("ciphertext terlalu pendek")
	}

	// Pisahkan nonce dan data yang terenkripsi
	nonce, ciphertext := enc[:nonceSize], enc[nonceSize:]

	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
