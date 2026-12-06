package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// GeneratePlainToken membuat 40 karakter hex acak, padanan dari bagian
// "rahasia" token Sanctum. Nilai ini hanya dikirim ke client SATU KALI
// (saat login) dan tidak pernah disimpan mentah di database — yang
// disimpan adalah hash-nya (lihat HashToken).
func GeneratePlainToken() (string, error) {
	buf := make([]byte, 20) // 20 byte -> 40 karakter hex
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// HashToken menghitung SHA-256 dari bagian rahasia token untuk disimpan
// di collection personal_access_tokens.
func HashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

// FormatBearerToken menggabungkan id record + bagian rahasia menjadi satu
// string yang dikirim ke client, mis. "665f1...|a1b2c3...". Formatnya sengaja
// dibuat mirip Sanctum ("{id}|{plainText}") supaya mudah dikenali dan
// gampang di-lookup lagi lewat id saat verifikasi request masuk.
func FormatBearerToken(id string, plain string) string {
	return fmt.Sprintf("%s|%s", id, plain)
}
