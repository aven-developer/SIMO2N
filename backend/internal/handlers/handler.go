package handlers

import (
	"go.mongodb.org/mongo-driver/mongo"

	"o2sn-backend/internal/services"
)

// Handler menampung dependency bersama seluruh controller (DB, service FCM,
// enkripsi NIK, direktori upload) — padanan dependency injection lewat
// constructor controller di Laravel.
type Handler struct {
	DB        *mongo.Database
	Fcm       *services.FcmService
	Crypto    *services.CryptoService
	Bagan     *services.BaganTurnamenService
	UploadDir string
}

func New(db *mongo.Database, fcm *services.FcmService, crypto *services.CryptoService, uploadDir string) *Handler {
	return &Handler{DB: db, Fcm: fcm, Crypto: crypto, Bagan: services.NewBaganTurnamenService(db), UploadDir: uploadDir}
}
