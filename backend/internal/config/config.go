package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config menampung semua nilai environment yang dibutuhkan aplikasi.
// Padanan dari .env / config/*.php di versi Laravel.
type Config struct {
	AppPort              string
	AppEnv               string
	MongoURI             string
	MongoDatabase        string
	UploadDir            string
	PublicBaseURL        string
	FirebaseCredentials  string
	SanctumTokenName     string // dipakai sebagai label token, hanya kosmetik
}

// Load membaca file .env (kalau ada) lalu fallback ke environment variable
// asli / nilai default. Dipanggil sekali di awal main().
func Load() *Config {
	_ = godotenv.Overload() // override existing env vars to ensure .env is used if present

	return &Config{
		AppPort:             getEnv("APP_PORT", "8000"),
		AppEnv:              getEnv("APP_ENV", "local"),
		MongoURI:            getEnv("MONGODB_URI", "mongodb://127.0.0.1:27017"),
		MongoDatabase:       getEnv("MONGODB_DATABASE", "o2sn_provinsi"),
		UploadDir:           getEnv("UPLOAD_DIR", "./uploads"),
		PublicBaseURL:       getEnv("APP_URL", "http://localhost:8000"),
		FirebaseCredentials: getEnv("FIREBASE_CREDENTIALS", "storage/firebase-credentials.json"),
		SanctumTokenName:    "android-app",
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
