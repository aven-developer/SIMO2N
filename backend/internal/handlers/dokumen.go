package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	"o2sn-backend/internal/middleware"
	"o2sn-backend/internal/models"
	"o2sn-backend/internal/response"
)

var jenisDokumenValid = map[string]bool{
	"ktp_kk": true, "akta_lahir": true, "pas_foto": true,
	"rekomendasi_sekolah": true, "sertifikat": true,
}

var wajibDokumen = []string{"ktp_kk", "akta_lahir", "pas_foto", "rekomendasi_sekolah"}

// allowedMIME maps allowed MIME types for document uploads.
var allowedMIME = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
}

// Store — POST /api/v1/peserta/{peserta}/dokumen — padanan DokumenController::store().
func (h *Handler) DokumenStore(c *gin.Context) {
	pesertaID, ok := parseObjectIDParam(c, "peserta")
	if !ok {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}

	// ── Least Privilege: sekolah hanya bisa upload dokumen peserta miliknya ──
	user := middleware.CurrentUser(c)
	if user.Role == "sekolah" && user.SekolahID != nil {
		var check models.Peserta
		ctxCheck, cancelCheck := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancelCheck()
		if err := h.DB.Collection("peserta").FindOne(ctxCheck, bson.M{"_id": pesertaID}).Decode(&check); err != nil {
			response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
			return
		}
		if check.SekolahID != *user.SekolahID {
			response.Error(c, http.StatusForbidden, "Anda tidak memiliki akses ke data peserta ini.", nil)
			return
		}
	}

	jenis := c.PostForm("jenis_dokumen")
	if !jenisDokumenValid[jenis] {
		response.Error(c, http.StatusUnprocessableEntity, "jenis_dokumen tidak valid.", nil)
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "File wajib diunggah.", nil)
		return
	}
	if fileHeader.Size > 5*1024*1024 {
		response.Error(c, http.StatusUnprocessableEntity, "Ukuran file maksimal 5MB.", nil)
		return
	}
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowedExt := map[string]bool{".pdf": true, ".jpg": true, ".jpeg": true, ".png": true}
	if !allowedExt[ext] {
		response.Error(c, http.StatusUnprocessableEntity, "Format file harus pdf, jpg, jpeg, atau png.", nil)
		return
	}

	// ── MIME Sniffing: validasi tipe file sesungguhnya ──
	src, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membaca file.", nil)
		return
	}
	defer src.Close()

	sniffBuf := make([]byte, 512)
	n, _ := src.Read(sniffBuf)
	detectedMIME := http.DetectContentType(sniffBuf[:n])
	if !allowedMIME[detectedMIME] {
		response.Error(c, http.StatusUnprocessableEntity,
			fmt.Sprintf("Tipe file tidak diizinkan (terdeteksi: %s). Hanya PDF, JPG, dan PNG.", detectedMIME), nil)
		return
	}
	// Reset reader back to beginning after sniffing
	src.Seek(0, io.SeekStart)

	destDir := filepath.Join(h.UploadDir, "dokumen", pesertaID.Hex())
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyiapkan penyimpanan file.", nil)
		return
	}

	fileName := fmt.Sprintf("%s%s", jenis, ext)
	destPath := filepath.Join(destDir, fileName)
	relativePath := filepath.Join("dokumen", pesertaID.Hex(), fileName)

	dst, err := os.Create(destPath)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan file.", nil)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan file.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	coll := h.DB.Collection("dokumen")
	update := bson.M{
		"$set": bson.M{
			"peserta_id":    pesertaID,
			"jenis_dokumen": jenis,
			"file_path":     relativePath,
			"status_upload": "diunggah",
		},
	}
	opts := options.Update().SetUpsert(true)
	if _, err := coll.UpdateOne(ctx, bson.M{"peserta_id": pesertaID, "jenis_dokumen": jenis}, update, opts); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan data dokumen.", nil)
		return
	}

	var dokumen models.Dokumen
	_ = coll.FindOne(ctx, bson.M{"peserta_id": pesertaID, "jenis_dokumen": jenis}).Decode(&dokumen)

	response.Success(c, http.StatusCreated, gin.H{
		"pesan": "Dokumen berhasil diunggah.",
		"data":  dokumen,
	})
}

// Index — GET /api/v1/peserta/{peserta}/dokumen — padanan DokumenController::index().
func (h *Handler) DokumenIndex(c *gin.Context) {
	pesertaID, ok := parseObjectIDParam(c, "peserta")
	if !ok {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}

	// ── Least Privilege: sekolah hanya bisa lihat dokumen peserta miliknya ──
	user := middleware.CurrentUser(c)
	if user.Role == "sekolah" && user.SekolahID != nil {
		var check models.Peserta
		ctxCheck, cancelCheck := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancelCheck()
		if err := h.DB.Collection("peserta").FindOne(ctxCheck, bson.M{"_id": pesertaID}).Decode(&check); err != nil {
			response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
			return
		}
		if check.SekolahID != *user.SekolahID {
			response.Error(c, http.StatusForbidden, "Anda tidak memiliki akses ke data peserta ini.", nil)
			return
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	cursor, err := h.DB.Collection("dokumen").Find(ctx, bson.M{"peserta_id": pesertaID})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat dokumen.", nil)
		return
	}
	defer cursor.Close(ctx)

	var dokumen []models.Dokumen
	if err := cursor.All(ctx, &dokumen); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat dokumen.", nil)
		return
	}

	terunggah := map[string]bool{}
	for _, d := range dokumen {
		terunggah[d.JenisDokumen] = true
	}
	lengkap := true
	for _, w := range wajibDokumen {
		if !terunggah[w] {
			lengkap = false
			break
		}
	}

	response.Success(c, http.StatusOK, gin.H{
		"lengkap": lengkap,
		"data":    dokumen,
	})
}
