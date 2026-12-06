package services

import (
	"context"
	"fmt"
	"log"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"

	"o2sn-backend/internal/models"
)

// FcmService — padanan langsung dari app/Services/FcmService.php.
type FcmService struct {
	client *messaging.Client
}

// NewFcmService menginisialisasi Firebase Admin SDK dari file kredensial
// service account (padanan FIREBASE_CREDENTIALS di .env versi Laravel).
// Kalau file kredensial tidak ada/gagal dimuat, service tetap dibuat tapi
// nonaktif (setiap kirim notifikasi akan di-skip + di-log), supaya API
// utama tidak ikut down hanya karena FCM belum dikonfigurasi.
func NewFcmService(credentialsPath string) *FcmService {
	ctx := context.Background()

	app, err := firebase.NewApp(ctx, nil, option.WithCredentialsFile(credentialsPath))
	if err != nil {
		log.Printf("FCM nonaktif: gagal memuat kredensial Firebase (%v)", err)
		return &FcmService{client: nil}
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		log.Printf("FCM nonaktif: gagal membuat messaging client (%v)", err)
		return &FcmService{client: nil}
	}

	return &FcmService{client: client}
}

// KirimKeUser — padanan FcmService::kirimKeUser().
func (f *FcmService) KirimKeUser(ctx context.Context, user *models.User, judul, isi string, data map[string]string) bool {
	if f.client == nil {
		return false
	}
	if user.FcmToken == "" {
		log.Printf("FCM dilewati: user %s belum punya fcm_token.", user.ID.Hex())
		return false
	}

	msg := &messaging.Message{
		Token: user.FcmToken,
		Notification: &messaging.Notification{
			Title: judul,
			Body:  isi,
		},
		Data: data,
	}

	if _, err := f.client.Send(ctx, msg); err != nil {
		log.Printf("Gagal mengirim notifikasi FCM: %v", err)
		return false
	}
	return true
}

// NotifikasiStatusVerifikasi — padanan FcmService::notifikasiStatusVerifikasi().
func (f *FcmService) NotifikasiStatusVerifikasi(ctx context.Context, user *models.User, namaPeserta, statusAkhir string) bool {
	pesanPerStatus := map[string]string{
		"valid":        fmt.Sprintf("Selamat! Pendaftaran atas nama %s dinyatakan VALID.", namaPeserta),
		"tidak_valid":  fmt.Sprintf("Pendaftaran atas nama %s TIDAK VALID — peserta pernah tercatat juara O2SN nasional/internasional.", namaPeserta),
		"belum_valid":  fmt.Sprintf("Pendaftaran atas nama %s BELUM VALID — data pelatih belum lengkap, mohon segera dilengkapi.", namaPeserta),
		"perlu_review": fmt.Sprintf("Pendaftaran atas nama %s memerlukan review manual oleh admin provinsi.", namaPeserta),
	}

	isi, ok := pesanPerStatus[statusAkhir]
	if !ok {
		isi = fmt.Sprintf("Status verifikasi %s telah diperbarui.", namaPeserta)
	}

	return f.KirimKeUser(ctx, user, "Update Status Verifikasi O2SN", isi, map[string]string{
		"status_akhir": statusAkhir,
		"tipe":         "verifikasi",
	})
}
