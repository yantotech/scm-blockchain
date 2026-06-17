package utils

import (
	"math/big"
	"github.com/ethereum/go-ethereum/crypto"
)

// Int256ToUint256 mengonversi big.Int bertanda (signed int256) ke representasi unsigned uint256 menggunakan Two's Complement.
// Ini diperlukan agar koordinat GPS negatif (seperti Latitude Jawa/Jakarta -6.x) dapat dikirim ke parameter uint256 di Smart Contract.
func Int256ToUint256(val *big.Int) *big.Int {
	if val.Sign() >= 0 {
		return val
	}
	twoTo256 := new(big.Int).Lsh(big.NewInt(1), 256)
	return new(big.Int).Add(twoTo256, val)
}

// UuidToBytes32 mengubah string UUID standar (misal: "123e4567-e89b-12d3-a456-426614174000")
// menjadi bytes32 menggunakan algoritma Keccak256.
// Aturan (Sesuai BLOCKCHAIN.md): Semua ID dalam ekosistem SCM harus di-hash sebelum dikirim ke smart contract untuk menghemat gas fee dan menstandarkan tipe data.
func UuidToBytes32(uuidStr string) [32]byte {
	// crypto.Keccak256 menghasilkan byte slice []byte
	hashSlice := crypto.Keccak256([]byte(uuidStr))
	
	var hashArray [32]byte
	copy(hashArray[:], hashSlice)
	return hashArray
}
