package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

// CryptoService menggantikan cast 'encrypted' Eloquent pada field `nik` di
// model Peserta (Laravel mengenkripsi otomatis pakai APP_KEY). Di Go kita
// panggil ini secara eksplisit di handler sebelum simpan/menampilkan NIK.
type CryptoService struct {
	key []byte // 32 byte -> AES-256
}

// NewCryptoService menerima APP_KEY dari environment, di-encode base64
// (format umum APP_KEY Laravel: "base64:xxxxx"). Kalau belum ada kunci yang
// valid, dibuatkan turunan sederhana dari string apa adanya (32 byte
// pertama) supaya aplikasi tetap bisa jalan di lingkungan development.
func NewCryptoService(appKey string) (*CryptoService, error) {
	key, err := deriveKey(appKey)
	if err != nil {
		return nil, err
	}
	return &CryptoService{key: key}, nil
}

func deriveKey(appKey string) ([]byte, error) {
	const prefix = "base64:"
	raw := appKey
	if len(raw) > len(prefix) && raw[:len(prefix)] == prefix {
		decoded, err := base64.StdEncoding.DecodeString(raw[len(prefix):])
		if err != nil {
			return nil, err
		}
		raw = string(decoded)
	}

	key := make([]byte, 32)
	copy(key, []byte(raw))
	return key, nil
}

// Encrypt mengenkripsi NIK sebelum disimpan ke MongoDB (AES-256-GCM).
func (c *CryptoService) Encrypt(plain string) (string, error) {
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt mengembalikan NIK asli dari nilai terenkripsi yang tersimpan.
func (c *CryptoService) Decrypt(encoded string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext NIK tidak valid")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
