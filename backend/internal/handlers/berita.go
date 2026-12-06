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
	"go.mongodb.org/mongo-driver/bson/primitive"

	"o2sn-backend/internal/middleware"
	"o2sn-backend/internal/models"
	"o2sn-backend/internal/mongoutil"
	"o2sn-backend/internal/response"
)

// Index — GET /api/v1/berita — padanan BeritaController::index().
func (h *Handler) BeritaIndex(c *gin.Context) {
	page, perPage := parsePageParams(c, 10)
	coll := h.DB.Collection("berita")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	pageResult, rows, err := mongoutil.Paginate(ctx, coll, bson.M{}, page, perPage, bson.D{{Key: "tanggal_publish", Value: -1}})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat berita.", nil)
		return
	}

	// Lengkapi nama penulis (padanan ->with('penulis:id,nama')).
	userIDs := map[primitive.ObjectID]bool{}
	for _, r := range rows {
		if id, ok := r["dibuat_oleh"].(primitive.ObjectID); ok {
			userIDs[id] = true
		}
	}
	ids := make([]primitive.ObjectID, 0, len(userIDs))
	for id := range userIDs {
		ids = append(ids, id)
	}
	namaPenulis := map[primitive.ObjectID]string{}
	if len(ids) > 0 {
		uCursor, err := h.DB.Collection("users").Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
		if err == nil {
			var users []struct {
				ID   primitive.ObjectID `bson:"_id"`
				Nama string             `bson:"nama"`
			}
			_ = uCursor.All(ctx, &users)
			for _, u := range users {
				namaPenulis[u.ID] = u.Nama
			}
		}
	}
	for _, r := range rows {
		if id, ok := r["dibuat_oleh"].(primitive.ObjectID); ok {
			r["penulis"] = gin.H{"id": id.Hex(), "nama": namaPenulis[id]}
		}
	}

	pageResult.Data = rows
	response.Success(c, http.StatusOK, gin.H{"data": pageResult})
}

// Store — POST /api/v1/admin/berita — padanan BeritaController::store().
func (h *Handler) BeritaStore(c *gin.Context) {
	judul := c.PostForm("judul")
	konten := c.PostForm("konten")
	if judul == "" || konten == "" {
		response.Error(c, http.StatusUnprocessableEntity, "judul dan konten wajib diisi.", nil)
		return
	}

	var gambarPath string
	if fileHeader, err := c.FormFile("gambar"); err == nil {
		if fileHeader.Size > 5*1024*1024 {
			response.Error(c, http.StatusUnprocessableEntity, "Ukuran gambar maksimal 5MB.", nil)
			return
		}
		ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
		allowedExt := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
		if !allowedExt[ext] {
			response.Error(c, http.StatusUnprocessableEntity, "Format gambar tidak didukung.", nil)
			return
		}

		src, err := fileHeader.Open()
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal membaca gambar.", nil)
			return
		}
		defer src.Close()

		// ── MIME Sniffing: validasi tipe file sesungguhnya ──
		sniffBuf := make([]byte, 512)
		n, _ := src.Read(sniffBuf)
		detectedMIME := http.DetectContentType(sniffBuf[:n])
		allowedImageMIME := map[string]bool{
			"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true,
		}
		if !allowedImageMIME[detectedMIME] {
			response.Error(c, http.StatusUnprocessableEntity,
				fmt.Sprintf("Tipe gambar tidak diizinkan (terdeteksi: %s).", detectedMIME), nil)
			return
		}
		src.Seek(0, io.SeekStart)

		destDir := filepath.Join(h.UploadDir, "berita")
		if err := os.MkdirAll(destDir, 0o755); err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal menyiapkan penyimpanan.", nil)
			return
		}
		fileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		destPath := filepath.Join(destDir, fileName)

		dst, err := os.Create(destPath)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal menyimpan gambar.", nil)
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, src); err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal menyimpan gambar.", nil)
			return
		}
		gambarPath = filepath.Join("berita", fileName)
	}

	user := middleware.CurrentUser(c)
	kategori := c.PostForm("kategori")
	berita := models.Berita{
		ID:             primitive.NewObjectID(),
		Judul:          judul,
		Konten:         konten,
		Kategori:       kategori,
		GambarPath:     gambarPath,
		DibuatOleh:     user.ID,
		TanggalPublish: time.Now(),
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if _, err := h.DB.Collection("berita").InsertOne(ctx, berita); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan berita.", nil)
		return
	}

	response.Success(c, http.StatusCreated, gin.H{
		"pesan": "Berita berhasil dipublikasikan.",
		"data":  berita,
	})
}

// Destroy — DELETE /api/v1/admin/berita/{berita} — padanan BeritaController::destroy().
func (h *Handler) BeritaDestroy(c *gin.Context) {
	id, ok := parseObjectIDParam(c, "berita")
	if !ok {
		response.Error(c, http.StatusNotFound, "Berita tidak ditemukan.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if _, err := h.DB.Collection("berita").DeleteOne(ctx, bson.M{"_id": id}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus berita.", nil)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"pesan": "Berita dihapus."})
}
