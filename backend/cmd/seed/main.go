// Perintah ini adalah padanan `php artisan db:seed` (database/seeders/DatabaseSeeder.php).
// Jalankan sekali di awal setup: go run ./cmd/seed
package main

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"

	"o2sn-backend/internal/config"
	"o2sn-backend/internal/db"
	"o2sn-backend/internal/models"
)

func main() {
	cfg := config.Load()

	database, client, err := db.Connect(cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		log.Fatalf("Gagal konek ke MongoDB: %v", err)
	}
	defer client.Disconnect(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	hash := func(pw string) string {
		h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal(err)
		}
		return string(h)
	}

	sekolah1 := models.Sekolah{
		ID: primitive.NewObjectID(), NamaSekolah: "SMA Negeri 1 Bangil", Npsn: "20501234",
		KabupatenKota: "Pasuruan", Alamat: "Jl. Raya Bangil No. 1", NoTelp: "0343-123456",
	}
	sekolah2 := models.Sekolah{
		ID: primitive.NewObjectID(), NamaSekolah: "SMA Negeri 2 Malang", Npsn: "20502345",
		KabupatenKota: "Malang", Alamat: "Jl. Ijen No. 10", NoTelp: "0341-654321",
	}
	if _, err := database.Collection("sekolah").InsertMany(ctx, []any{sekolah1, sekolah2}); err != nil {
		log.Fatalf("Gagal seed sekolah: %v", err)
	}

	var cabangDocs []any
	for _, nama := range []string{"Renang", "Atletik", "Bulu Tangkis", "Karate", "Pencak Silat"} {
		cabangDocs = append(cabangDocs, models.CabangLomba{
			ID: primitive.NewObjectID(), NamaCabang: nama, KuotaPerSekolah: 2,
			StatusAktif: true, TahunAjaran: "2025/2026",
		})
	}
	if _, err := database.Collection("cabang_lomba").InsertMany(ctx, cabangDocs); err != nil {
		log.Fatalf("Gagal seed cabang_lomba: %v", err)
	}

	users := []models.User{
		{ID: primitive.NewObjectID(), Nama: "Admin Provinsi Jawa Timur", Email: "admin@o2sn-provinsi.go.id", Password: hash("password123"), Role: "admin_provinsi"},
		{ID: primitive.NewObjectID(), Nama: "Budi Verifikator", Email: "verifikator@o2sn-provinsi.go.id", Password: hash("password123"), Role: "verifikator"},
		{ID: primitive.NewObjectID(), Nama: "Operator SMA Negeri 1 Bangil", Email: "sekolah1@o2sn-provinsi.go.id", Password: hash("password123"), Role: "sekolah", SekolahID: &sekolah1.ID},
		{ID: primitive.NewObjectID(), Nama: "Operator SMA Negeri 2 Malang", Email: "sekolah2@o2sn-provinsi.go.id", Password: hash("password123"), Role: "sekolah", SekolahID: &sekolah2.ID},
	}
	var userDocs []any
	for _, u := range users {
		userDocs = append(userDocs, u)
	}
	if _, err := database.Collection("users").InsertMany(ctx, userDocs); err != nil {
		log.Fatalf("Gagal seed users: %v", err)
	}

	tglAndi := time.Date(2009, 5, 14, 0, 0, 0, 0, time.UTC)
	tglSiti := time.Date(2008, 11, 2, 0, 0, 0, 0, time.UTC)
	riwayat := []any{
		models.RiwayatJuara{
			ID: primitive.NewObjectID(), Nisn: "0051234567", NamaLengkap: "Andi Saputra",
			TanggalLahir: &tglAndi, Tingkat: "nasional", Tahun: 2023, CabangLomba: "Renang",
			Peringkat: "Juara 1", SumberData: "Arsip Puspresnas 2023",
		},
		models.RiwayatJuara{
			ID: primitive.NewObjectID(), NamaLengkap: "Siti Rahmawati",
			TanggalLahir: &tglSiti, Tingkat: "internasional", Tahun: 2022, CabangLomba: "Bulu Tangkis",
			Peringkat: "Juara 2", SumberData: "Arsip Kemendikbud 2022",
		},
	}
	if _, err := database.Collection("riwayat_juara").InsertMany(ctx, riwayat); err != nil {
		log.Fatalf("Gagal seed riwayat_juara: %v", err)
	}

	// Index unik/umum, padanan isi migration Laravel.
	ensureIndexes(ctx, database)

	log.Println("Seeder selesai. Login demo:")
	log.Println("  admin@o2sn-provinsi.go.id / password123 (admin_provinsi)")
	log.Println("  verifikator@o2sn-provinsi.go.id / password123 (verifikator)")
	log.Println("  sekolah1@o2sn-provinsi.go.id / password123 (sekolah)")
}
