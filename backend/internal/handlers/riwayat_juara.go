package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"o2sn-backend/internal/models"
	"o2sn-backend/internal/mongoutil"
	"o2sn-backend/internal/response"
	"o2sn-backend/internal/services"
)

// Index — GET /api/v1/admin/riwayat-juara — padanan RiwayatJuaraController::index().
func (h *Handler) RiwayatJuaraIndex(c *gin.Context) {
	page, perPage := parsePageParams(c, 20)
	filter := bson.M{}
	if search := c.Query("search"); search != "" {
		filter["nama_lengkap"] = bson.M{"$regex": regexp.QuoteMeta(search), "$options": "i"}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	pageResult, rows, err := mongoutil.Paginate(ctx, h.DB.Collection("riwayat_juara"), filter, page, perPage, bson.D{{Key: "_id", Value: -1}})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat data riwayat juara.", nil)
		return
	}

	pageResult.Data = rows
	response.Success(c, http.StatusOK, gin.H{"data": pageResult})
}

type riwayatJuaraStoreRequest struct {
	Nisn         string `json:"nisn"`
	NamaLengkap  string `json:"nama_lengkap" binding:"required"`
	TanggalLahir string `json:"tanggal_lahir"`
	Tingkat      string `json:"tingkat" binding:"required,oneof=nasional internasional"`
	Tahun        int    `json:"tahun" binding:"required,min=2000,max=2100"`
	CabangLomba  string `json:"cabang_lomba" binding:"required"`
	Peringkat    string `json:"peringkat"`
	SumberData   string `json:"sumber_data"`
}

// Store — POST /api/v1/admin/riwayat-juara — padanan RiwayatJuaraController::store().
func (h *Handler) RiwayatJuaraStore(c *gin.Context) {
	var req riwayatJuaraStoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	riwayat := models.RiwayatJuara{
		ID:          primitive.NewObjectID(),
		Nisn:        req.Nisn,
		NamaLengkap: req.NamaLengkap,
		Tingkat:     req.Tingkat,
		Tahun:       req.Tahun,
		CabangLomba: req.CabangLomba,
		Peringkat:   req.Peringkat,
		SumberData:  req.SumberData,
	}
	if req.TanggalLahir != "" {
		if t, ok := parseTanggal(req.TanggalLahir); ok {
			riwayat.TanggalLahir = &t
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if _, err := h.DB.Collection("riwayat_juara").InsertOne(ctx, riwayat); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan data.", nil)
		return
	}

	response.Success(c, http.StatusCreated, gin.H{
		"pesan": "Data riwayat juara berhasil ditambahkan.",
		"data":  riwayat,
	})
}

// HapusBanyak — POST /api/v1/admin/riwayat-juara/hapus-banyak — hapus banyak
// data riwayat juara sekaligus berdasarkan daftar id.
func (h *Handler) RiwayatJuaraHapusBanyak(c *gin.Context) {
	var req struct {
		IDs []string `json:"ids" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Daftar id wajib dikirim.", nil)
		return
	}

	var ids []primitive.ObjectID
	for _, idStr := range req.IDs {
		oid, err := primitive.ObjectIDFromHex(idStr)
		if err != nil {
			response.Error(c, http.StatusUnprocessableEntity, "Ada id yang tidak valid: "+idStr, nil)
			return
		}
		ids = append(ids, oid)
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	res, err := h.DB.Collection("riwayat_juara").DeleteMany(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus data.", nil)
		return
	}

	response.Success(c, http.StatusOK, gin.H{
		"pesan": fmt.Sprintf("%d data riwayat juara berhasil dihapus.", res.DeletedCount),
	})
}

// Destroy — DELETE /api/v1/admin/riwayat-juara/:id — hapus satu data riwayat juara.
func (h *Handler) RiwayatJuaraDestroy(c *gin.Context) {
	id, ok := parseObjectIDParam(c, "id")
	if !ok {
		response.Error(c, http.StatusNotFound, "Data riwayat juara tidak ditemukan.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	res, err := h.DB.Collection("riwayat_juara").DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus data riwayat juara.", nil)
		return
	}
	if res.DeletedCount == 0 {
		response.Error(c, http.StatusNotFound, "Data riwayat juara tidak ditemukan.", nil)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"pesan": "Data riwayat juara dihapus."})
}

// Impor — POST /api/v1/admin/riwayat-juara/impor — padanan RiwayatJuaraController::impor().
// Format kolom yang diharapkan: nisn, nama_lengkap, tanggal_lahir, tingkat,
// tahun, cabang_lomba, peringkat, sumber_data.
func (h *Handler) RiwayatJuaraImpor(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "File wajib diunggah (xlsx/csv).", nil)
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membaca file.", nil)
		return
	}
	defer src.Close()

	fileBytes, err := io.ReadAll(src)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membaca file.", nil)
		return
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))

	var rows []services.RiwayatJuaraImportRow
	var errs []string
	switch ext {
	case ".csv":
		rows, errs, err = services.ParseRiwayatJuaraCSV(fileBytes)
	case ".xlsx":
		rows, errs, err = services.ParseRiwayatJuaraExcel(fileBytes)
	default:
		response.Error(c, http.StatusUnprocessableEntity, "Format file tidak didukung. Gunakan file .xlsx atau .csv.", nil)
		return
	}
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Format file tidak bisa dibaca, pastikan file .xlsx/.csv yang valid. "+err.Error(), nil)
		return
	}
	if len(rows) == 0 {
		response.Error(c, http.StatusUnprocessableEntity, "Tidak ada data valid yang ditemukan dalam file.", errs)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	var docs []any
	for _, r := range rows {
		docs = append(docs, models.RiwayatJuara{
			ID:           primitive.NewObjectID(),
			Nisn:         r.Nisn,
			NamaLengkap:  r.NamaLengkap,
			TanggalLahir: r.TanggalLahir,
			Tingkat:      r.Tingkat,
			Tahun:        r.Tahun,
			CabangLomba:  r.CabangLomba,
			Peringkat:    r.Peringkat,
			SumberData:   r.SumberData,
		})
	}

	jumlahBerhasil := 0
	if len(docs) > 0 {
		result, err := h.DB.Collection("riwayat_juara").InsertMany(ctx, docs)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Gagal menyimpan sebagian/seluruh data impor.", nil)
			return
		}
		jumlahBerhasil = len(result.InsertedIDs)
	}

	response.Success(c, http.StatusOK, gin.H{
		"pesan":    fmt.Sprintf("Impor selesai. %d data riwayat juara berhasil ditambahkan.", jumlahBerhasil),
		"jumlah":   jumlahBerhasil,
		"gagal":    len(errs),
		"errDetail": errs,
	})
}
