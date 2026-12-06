package services

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// SrikandiExportService — Interface skeleton untuk integrasi API SRIKANDI (Tahap 10).
// Karena setiap daerah/instansi pemerintah memiliki portal SRIKANDI dan aturan
// autentikasi yang berbeda-beda, ini disiapkan sebagai mock/skeleton.
type SrikandiExportService interface {
	UploadBeritaAcara(ctx context.Context, cabangLombaID primitive.ObjectID, pdfFilePath string) error
	UploadSKJuara(ctx context.Context, cabangLombaID primitive.ObjectID, pdfFilePath string) error
}

type DefaultSrikandiService struct {
	ApiUrl   string
	ApiToken string
}

func NewSrikandiService(url, token string) *DefaultSrikandiService {
	return &DefaultSrikandiService{
		ApiUrl:   url,
		ApiToken: token,
	}
}

// UploadBeritaAcara menyimulasikan proses upload dokumen BA Verifikasi ke server SRIKANDI.
func (s *DefaultSrikandiService) UploadBeritaAcara(ctx context.Context, cabangLombaID primitive.ObjectID, pdfFilePath string) error {
	log.Printf("[SRIKANDI MOCK] Uploading Berita Acara for cabang %s to %s", cabangLombaID.Hex(), s.ApiUrl)
	// TODO: Implementasi HTTP multipart/form-data ke API instansi terkait
	return nil
}

// UploadSKJuara menyimulasikan proses upload SK Juara ke server SRIKANDI.
func (s *DefaultSrikandiService) UploadSKJuara(ctx context.Context, cabangLombaID primitive.ObjectID, pdfFilePath string) error {
	log.Printf("[SRIKANDI MOCK] Uploading SK Juara for cabang %s to %s", cabangLombaID.Hex(), s.ApiUrl)
	// TODO: Implementasi HTTP multipart/form-data ke API instansi terkait
	return nil
}
