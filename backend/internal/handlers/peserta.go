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
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"o2sn-backend/internal/middleware"
	"o2sn-backend/internal/models"
	"o2sn-backend/internal/mongoutil"
	"o2sn-backend/internal/response"
	"o2sn-backend/internal/services"
)

// pesertaLookupPipeline menambahkan $lookup untuk sekolah, cabang_lomba, dan
// pelatih ke sebuah pipeline yang sudah punya $match — padanan dari
// Peserta::with(['sekolah', 'cabangLomba', 'pelatih']) di Eloquent.
func pesertaLookupPipeline(match bson.M, sort bson.D, skip, limit int64) mongo.Pipeline {
	stages := mongo.Pipeline{
		{{Key: "$match", Value: match}},
	}
	if sort != nil {
		stages = append(stages, bson.D{{Key: "$sort", Value: sort}})
	}
	if skip > 0 {
		stages = append(stages, bson.D{{Key: "$skip", Value: skip}})
	}
	if limit > 0 {
		stages = append(stages, bson.D{{Key: "$limit", Value: limit}})
	}
	stages = append(stages,
		bson.D{{Key: "$lookup", Value: bson.M{"from": "sekolah", "localField": "sekolah_id", "foreignField": "_id", "as": "sekolah"}}},
		bson.D{{Key: "$unwind", Value: bson.M{"path": "$sekolah", "preserveNullAndEmptyArrays": true}}},
		bson.D{{Key: "$lookup", Value: bson.M{"from": "cabang_lomba", "localField": "cabang_lomba_id", "foreignField": "_id", "as": "cabang_lomba"}}},
		bson.D{{Key: "$unwind", Value: bson.M{"path": "$cabang_lomba", "preserveNullAndEmptyArrays": true}}},
		bson.D{{Key: "$lookup", Value: bson.M{"from": "pelatih", "localField": "_id", "foreignField": "peserta_id", "as": "pelatih_arr"}}},
		bson.D{{Key: "$addFields", Value: bson.M{"pelatih": bson.M{"$arrayElemAt": []any{"$pelatih_arr", 0}}}}},
	)
	return stages
}

// Index — GET /api/v1/peserta — padanan PesertaController::index().
func (h *Handler) PesertaIndex(c *gin.Context) {
	user := middleware.CurrentUser(c)
	coll := h.DB.Collection("peserta")

	match := bson.M{}
	if user.Role == "sekolah" && user.SekolahID != nil {
		match["sekolah_id"] = *user.SekolahID
	}
	if status := c.Query("status_verifikasi"); status != "" {
		match["status_verifikasi"] = status
	}
	if cabangID := c.Query("cabang_lomba_id"); cabangID != "" {
		if oid, err := primitive.ObjectIDFromHex(cabangID); err == nil {
			match["cabang_lomba_id"] = oid
		}
	}
	if search := c.Query("search"); search != "" {
		match["nama_lengkap"] = bson.M{"$regex": regexp.QuoteMeta(search), "$options": "i"}
	}

	page, perPage := parsePageParams(c, 20)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	pageResult, _, err := mongoutil.Paginate(ctx, coll, match, page, perPage, bson.D{{Key: "updated_at", Value: -1}})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat data peserta.", nil)
		return
	}

	pipeline := pesertaLookupPipeline(match, bson.D{{Key: "updated_at", Value: -1}}, int64((page-1)*perPage), int64(perPage))
	cursor, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat data peserta.", nil)
		return
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat data peserta.", nil)
		return
	}

	// NIK disimpan terenkripsi; dekripsi agar tampil pada daftar/form (role
	// juri tidak menerima NIK karena tidak memerlukannya).
	if user.Role != "juri" {
		for i := range results {
			if nikRaw, ok := results[i]["nik"].(string); ok && nikRaw != "" {
				if plain, err := h.Crypto.Decrypt(nikRaw); err == nil {
					results[i]["nik"] = plain
				}
			}
		}
	}

	pageResult.Data = results
	response.Success(c, http.StatusOK, gin.H{"data": pageResult})
}

type pesertaStoreRequest struct {
	CabangLombaID      string `json:"cabang_lomba_id" binding:"required"`
	NamaLengkap        string `json:"nama_lengkap" binding:"required"`
	Nisn               string `json:"nisn" binding:"required"`
	Nik                string `json:"nik" binding:"required"`
	TanggalLahir       string `json:"tanggal_lahir" binding:"required"`
	JenisKelamin       string `json:"jenis_kelamin" binding:"required,oneof=L P"`
	PelatihNamaLengkap string `json:"pelatih_nama_lengkap" binding:"required"`
	PelatihNipNuptk    string `json:"pelatih_nip_nuptk"`
	PelatihNoHp        string `json:"pelatih_no_hp" binding:"required"`
	PelatihNoSertifikat string `json:"pelatih_no_sertifikat"`
	AsalSekolah        string `json:"asal_sekolah"`
	AsalKabKota        string `json:"asal_kabkota"`
}

// Store — POST /api/v1/peserta — padanan PesertaController::store().
func (h *Handler) PesertaStore(c *gin.Context) {
	// ── Cek pengaturan: pendaftaran harus dibuka ──
	ctxPeng, cancelPeng := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancelPeng()
	pengaturan := h.AmbilPengaturan(ctxPeng)
	if !pengaturan.BukaPendaftaranPeserta {
		response.Error(c, http.StatusForbidden, "Pendaftaran O2SN saat ini ditutup oleh panitia.", nil)
		return
	}

	var req pesertaStoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	cabangID, err := primitive.ObjectIDFromHex(req.CabangLombaID)
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "cabang_lomba_id tidak valid.", nil)
		return
	}

	tgl, ok := parseTanggal(req.TanggalLahir)
	if !ok {
		response.Error(c, http.StatusUnprocessableEntity, "Format tanggal_lahir tidak valid (YYYY-MM-DD).", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	user := middleware.CurrentUser(c)
	var finalSekolahID primitive.ObjectID

	if user.SekolahID != nil {
		finalSekolahID = *user.SekolahID
	} else {
		if req.AsalSekolah == "" {
			response.Error(c, http.StatusUnprocessableEntity, "Akun ini tidak terhubung dengan data sekolah, harap isi Asal Sekolah.", nil)
			return
		}
		
		// Admin mendaftarkan peserta: Cari atau buat data sekolah
		var s models.Sekolah
		err := h.DB.Collection("sekolah").FindOne(ctx, bson.M{"nama_sekolah": req.AsalSekolah}).Decode(&s)
		if err == nil {
			finalSekolahID = s.ID
		} else {
			// Buat sekolah baru (NPSN dibuat unik agar tidak melanggar index)
			newS := models.Sekolah{
				ID:            primitive.NewObjectID(),
				NamaSekolah:   req.AsalSekolah,
				Npsn:          "TMP-" + primitive.NewObjectID().Hex(), // default unik
				KabupatenKota: req.AsalKabKota,
			}
			h.DB.Collection("sekolah").InsertOne(ctx, newS)
			finalSekolahID = newS.ID
		}
	}

	// Cek unik NISN — padanan aturan validasi 'unique:peserta,nisn'
	existing := h.DB.Collection("peserta").FindOne(ctx, bson.M{"nisn": req.Nisn})
	if existing.Err() == nil {
		response.Error(c, http.StatusUnprocessableEntity, "NISN sudah terdaftar.", nil)
		return
	}

	nikEncrypted, err := h.Crypto.Encrypt(req.Nik)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memproses data.", nil)
		return
	}

	peserta := models.Peserta{
		ID:               primitive.NewObjectID(),
		SekolahID:        finalSekolahID,
		CabangLombaID:    cabangID,
		NamaLengkap:      req.NamaLengkap,
		Nisn:             req.Nisn,
		Nik:              nikEncrypted,
		TanggalLahir:     tgl,
		JenisKelamin:     req.JenisKelamin,
		StatusVerifikasi: "menunggu",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if _, err := h.DB.Collection("peserta").InsertOne(ctx, peserta); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan pendaftaran.", nil)
		return
	}

	pelatih := models.Pelatih{
		ID:          primitive.NewObjectID(),
		PesertaID:   peserta.ID,
		NamaLengkap: req.PelatihNamaLengkap,
		NipNuptk:    req.PelatihNipNuptk,
		NoHp:        req.PelatihNoHp,
		NoSertifikat: req.PelatihNoSertifikat,
	}
	pelatih.StatusKelengkapan = pelatih.HitungKelengkapan()

	if _, err := h.DB.Collection("pelatih").InsertOne(ctx, pelatih); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan data pelatih.", nil)
		return
	}

	peserta.Pelatih = &pelatih
	response.Success(c, http.StatusCreated, gin.H{
		"pesan": "Pendaftaran berhasil disimpan, menunggu verifikasi.",
		"data":  peserta,
	})
}

// Show — GET /api/v1/peserta/{peserta} — padanan PesertaController::show().
func (h *Handler) PesertaShow(c *gin.Context) {
	id, ok := parseObjectIDParam(c, "peserta")
	if !ok {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// ── Least Privilege: sekolah hanya bisa lihat peserta miliknya ──
	user := middleware.CurrentUser(c)
	if user.Role == "sekolah" && user.SekolahID != nil {
		var check models.Peserta
		if err := h.DB.Collection("peserta").FindOne(ctx, bson.M{"_id": id}).Decode(&check); err != nil {
			response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
			return
		}
		if check.SekolahID != *user.SekolahID {
			response.Error(c, http.StatusForbidden, "Anda tidak memiliki akses ke data peserta ini.", nil)
			return
		}
	}

	pipeline := pesertaLookupPipeline(bson.M{"_id": id}, nil, 0, 0)
	cursor, err := h.DB.Collection("peserta").Aggregate(ctx, pipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat data peserta.", nil)
		return
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil || len(results) == 0 {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}
	peserta := results[0]

	if user.Role != "juri" {
		if nikRaw, ok := peserta["nik"].(string); ok && nikRaw != "" {
			if plain, err := h.Crypto.Decrypt(nikRaw); err == nil {
				peserta["nik"] = plain
			}
		}
	}

	var dokumen []models.Dokumen
	dCursor, err := h.DB.Collection("dokumen").Find(ctx, bson.M{"peserta_id": id})
	if err == nil {
		_ = dCursor.All(ctx, &dokumen)
	}
	peserta["dokumen"] = dokumen

	var logs []models.VerifikasiLog
	lCursor, err := h.DB.Collection("verifikasi_logs").Find(ctx, bson.M{"peserta_id": id})
	if err == nil {
		_ = lCursor.All(ctx, &logs)
	}
	peserta["verifikasi_logs"] = logs

	response.Success(c, http.StatusOK, gin.H{"data": peserta})
}

// (Menggunakan pesertaStoreRequest untuk update secara utuh)

// Update — PUT /api/v1/peserta/{peserta} — padanan PesertaController::update().
func (h *Handler) PesertaUpdate(c *gin.Context) {
	id, ok := parseObjectIDParam(c, "peserta")
	if !ok {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}

	var req pesertaStoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	cabangID, err := primitive.ObjectIDFromHex(req.CabangLombaID)
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "cabang_lomba_id tidak valid.", nil)
		return
	}

	tgl, ok := parseTanggal(req.TanggalLahir)
	if !ok {
		response.Error(c, http.StatusUnprocessableEntity, "Format tanggal_lahir tidak valid (YYYY-MM-DD).", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	user := middleware.CurrentUser(c)
	var check models.Peserta
	if err := h.DB.Collection("peserta").FindOne(ctx, bson.M{"_id": id}).Decode(&check); err != nil {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}

	// ── Least Privilege: sekolah hanya bisa update peserta miliknya ──
	if user.Role == "sekolah" && user.SekolahID != nil {
		if check.SekolahID != *user.SekolahID {
			response.Error(c, http.StatusForbidden, "Anda tidak memiliki akses ke data peserta ini.", nil)
			return
		}
	}

	var finalSekolahID primitive.ObjectID = check.SekolahID
	if user.Role != "sekolah" && req.AsalSekolah != "" {
		// Admin update asal sekolah
		var s models.Sekolah
		err := h.DB.Collection("sekolah").FindOne(ctx, bson.M{"nama_sekolah": req.AsalSekolah}).Decode(&s)
		if err == nil {
			finalSekolahID = s.ID
		} else {
			newS := models.Sekolah{
				ID:            primitive.NewObjectID(),
				NamaSekolah:   req.AsalSekolah,
				Npsn:          "TMP-" + primitive.NewObjectID().Hex(),
				KabupatenKota: req.AsalKabKota,
			}
			h.DB.Collection("sekolah").InsertOne(ctx, newS)
			finalSekolahID = newS.ID
		}
	}

	// Cek NISN unik (kecuali untuk dirinya sendiri)
	existing := h.DB.Collection("peserta").FindOne(ctx, bson.M{"nisn": req.Nisn, "_id": bson.M{"$ne": id}})
	if existing.Err() == nil {
		response.Error(c, http.StatusUnprocessableEntity, "NISN sudah terdaftar pada peserta lain.", nil)
		return
	}

	nikEncrypted, err := h.Crypto.Encrypt(req.Nik)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memproses data.", nil)
		return
	}

	setPeserta := bson.M{
		"cabang_lomba_id": cabangID,
		"nama_lengkap":    req.NamaLengkap,
		"nisn":            req.Nisn,
		"nik":             nikEncrypted,
		"tanggal_lahir":   tgl,
		"jenis_kelamin":   req.JenisKelamin,
		"sekolah_id":      finalSekolahID,
		"updated_at":      time.Now(),
	}

	if _, err := h.DB.Collection("peserta").UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": setPeserta}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memperbarui data peserta.", nil)
		return
	}

	// Update Pelatih
	setPelatih := bson.M{
		"nama_lengkap": req.PelatihNamaLengkap,
		"nip_nuptk":    req.PelatihNipNuptk,
		"no_hp":        req.PelatihNoHp,
		"no_sertifikat": req.PelatihNoSertifikat,
	}
	h.DB.Collection("pelatih").UpdateOne(ctx, bson.M{"peserta_id": id}, bson.M{"$set": setPelatih})

	// ── Sinkronkan kabupaten ke data sekolah yang sudah ada (admin maupun
	// sekolah) supaya "Asal Kab/Kota" tetap tampil setelah diupdate ──
	if req.AsalKabKota != "" {
		h.DB.Collection("sekolah").UpdateOne(ctx, bson.M{"_id": finalSekolahID}, bson.M{"$set": bson.M{"kabupaten_kota": req.AsalKabKota}})
	}

	// ── Peserta "kurang_syarat" yang datanya sudah dilengkapi → otomatis
	// menjadi "valid" setelah disimpan. Kelengkapan dihitung ulang dari SEMUA
	// field (peserta + pelatih); placeholder "-" dianggap kosong. Kalau masih
	// ada yang kosong, tetap "kurang_syarat" supaya pihak sekolah tahu belum
	// selesai melengkapi.
	if check.StatusVerifikasi == "kurang_syarat" {
		bersih := func(s string) string { return strings.ReplaceAll(strings.TrimSpace(s), "-", "") }

		// Re-check kelengkapan data peserta
		pesertaLengkap := bersih(req.NamaLengkap) != "" &&
			bersih(req.Nisn) != "" &&
			bersih(req.Nik) != "" &&
			!tgl.IsZero() &&
			bersih(req.JenisKelamin) != "" &&
			finalSekolahID != primitive.NilObjectID &&
			cabangID != primitive.NilObjectID

		// Re-check kelengkapan data pelatih
		pelatihLengkap := false
		var pelatih models.Pelatih
		if err := h.DB.Collection("pelatih").FindOne(ctx, bson.M{"peserta_id": id}).Decode(&pelatih); err == nil {
			pelatihLengkap = bersih(pelatih.NamaLengkap) != "" && bersih(pelatih.NipNuptk) != "" && bersih(pelatih.NoHp) != ""
			h.DB.Collection("pelatih").UpdateOne(ctx, bson.M{"_id": pelatih.ID}, bson.M{"$set": bson.M{"status_kelengkapan": pelatihLengkap}})
		}

		statusAkhir := "kurang_syarat"
		if pesertaLengkap && pelatihLengkap {
			statusAkhir = "valid"
		}
		h.DB.Collection("peserta").UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"status_verifikasi": statusAkhir}})
	}

	var updated models.Peserta
	_ = h.DB.Collection("peserta").FindOne(ctx, bson.M{"_id": id}).Decode(&updated)

	response.Success(c, http.StatusOK, gin.H{"data": updated})
}

// Destroy — DELETE /api/v1/peserta/{peserta}
func (h *Handler) PesertaDestroy(c *gin.Context) {
	id, ok := parseObjectIDParam(c, "peserta")
	if !ok {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	user := middleware.CurrentUser(c)
	var check models.Peserta
	if err := h.DB.Collection("peserta").FindOne(ctx, bson.M{"_id": id}).Decode(&check); err != nil {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}

	// Least Privilege
	if user.Role == "sekolah" && user.SekolahID != nil {
		if check.SekolahID != *user.SekolahID {
			response.Error(c, http.StatusForbidden, "Anda tidak memiliki akses ke data peserta ini.", nil)
			return
		}
	}

	// Hapus seluruh data terkait peserta
	h.DB.Collection("peserta").DeleteOne(ctx, bson.M{"_id": id})
	h.DB.Collection("pelatih").DeleteOne(ctx, bson.M{"peserta_id": id})
	h.DB.Collection("dokumen").DeleteMany(ctx, bson.M{"peserta_id": id})
	h.DB.Collection("penilaian").DeleteMany(ctx, bson.M{"peserta_id": id})
	h.DB.Collection("verifikasi_logs").DeleteMany(ctx, bson.M{"peserta_id": id})

	response.Success(c, http.StatusOK, gin.H{"pesan": "Peserta beserta data terkait berhasil dihapus."})
}

// HapusBanyak — POST /api/v1/peserta/hapus-banyak — hapus banyak peserta sekaligus.
func (h *Handler) PesertaHapusBanyak(c *gin.Context) {
	var req struct {
		IDs []string `json:"ids" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Daftar id wajib dikirim.", nil)
		return
	}

	user := middleware.CurrentUser(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	var ids []primitive.ObjectID
	for _, raw := range req.IDs {
		id, err := primitive.ObjectIDFromHex(raw)
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		response.Error(c, http.StatusUnprocessableEntity, "Tidak ada id valid.", nil)
		return
	}

	filter := bson.M{"_id": bson.M{"$in": ids}}

	// Least Privilege: sekolah hanya boleh hapus pesertanya sendiri
	if user.Role == "sekolah" && user.SekolahID != nil {
		filter["sekolah_id"] = *user.SekolahID
	}

	// Cari semua peserta yang akan dihapus
	cursor, err := h.DB.Collection("peserta").Find(ctx, filter, options.Find().SetProjection(bson.M{"_id": 1}))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mencari data peserta.", nil)
		return
	}
	var found []struct {
		ID primitive.ObjectID `bson:"_id"`
	}
	if err := cursor.All(ctx, &found); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memproses data peserta.", nil)
		return
	}
	if len(found) == 0 {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan atau tidak memiliki akses.", nil)
		return
	}

	var foundIDs []primitive.ObjectID
	for _, f := range found {
		foundIDs = append(foundIDs, f.ID)
	}

	// Hapus semua data terkait
	h.DB.Collection("peserta").DeleteMany(ctx, bson.M{"_id": bson.M{"$in": foundIDs}})
	h.DB.Collection("pelatih").DeleteMany(ctx, bson.M{"peserta_id": bson.M{"$in": foundIDs}})
	h.DB.Collection("dokumen").DeleteMany(ctx, bson.M{"peserta_id": bson.M{"$in": foundIDs}})
	h.DB.Collection("penilaian").DeleteMany(ctx, bson.M{"peserta_id": bson.M{"$in": foundIDs}})
	h.DB.Collection("verifikasi_logs").DeleteMany(ctx, bson.M{"peserta_id": bson.M{"$in": foundIDs}})

	response.Success(c, http.StatusOK, gin.H{
		"pesan":   fmt.Sprintf("%d peserta beserta data terkait berhasil dihapus.", len(foundIDs)),
		"hapus":   len(foundIDs),
	})
}

// Impor — POST /api/v1/peserta/impor — impor banyak peserta sekaligus dari
// file .xlsx/.csv (polanya meniru RiwayatJuaraImpor; data DITAMBAHKAN, tidak
// menghapus data lama). Kolom wajib: nisn | nama_lengkap | cabang_lomba.
func (h *Handler) PesertaImpor(c *gin.Context) {
	// ── Cek pengaturan: pendaftaran harus dibuka ──
	ctxPeng, cancelPeng := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancelPeng()
	peng := h.AmbilPengaturan(ctxPeng)
	if !peng.BukaPendaftaranPeserta {
		response.Error(c, http.StatusForbidden, "Pendaftaran O2SN saat ini ditutup oleh panitia.", nil)
		return
	}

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

	var rows []services.PesertaImportRow
	var errs []string
	switch ext {
	case ".csv":
		rows, errs, err = services.ParsePesertaCSV(fileBytes)
	case ".xlsx":
		rows, errs, err = services.ParsePesertaExcel(fileBytes)
	default:
		response.Error(c, http.StatusUnprocessableEntity, "Format file tidak didukung. Gunakan file .xlsx atau .csv.", nil)
		return
	}
	if err != nil {
		response.Error(c, http.StatusUnprocessableEntity, err.Error(), nil)
		return
	}

	var daftarGagal []string
	if len(errs) > 0 {
		daftarGagal = append(daftarGagal, errs...)
	}

	if len(rows) == 0 {
		if len(daftarGagal) > 0 {
			response.Error(c, http.StatusUnprocessableEntity, "Tidak ada data yang valid untuk diimpor.", daftarGagal)
		} else {
			response.Error(c, http.StatusUnprocessableEntity, "Tidak ada data peserta ditemukan pada file.", nil)
		}
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	user := middleware.CurrentUser(c)

	// Cache lookup agar tidak query berulang-ulang untuk baris yang sama.
	cabangByName := map[string]primitive.ObjectID{}
	sekolahByName := map[string]primitive.ObjectID{}

	berhasil := 0
	diperbarui := 0
	autoTidakValid := 0
	perluVerifikasiCount := 0
	menungguCount := 0
	var detailPerluVerifikasi []gin.H

	for _, r := range rows {
		rowLabel := fmt.Sprintf("%s (NISN %s)", r.NamaLengkap, r.Nisn)

		// ── Cabang lomba (wajib, cocokkan nama — tidak peka huruf besar/kecil
		// dan spasi di kiri/kanan) ──
		cabangID, ok := cabangByName[r.CabangLomba]
		if !ok {
			var cb models.CabangLomba
			namaCari := strings.TrimSpace(r.CabangLomba)
			lookupCabang := bson.M{"nama_cabang": bson.M{"$regex": "^" + regexp.QuoteMeta(namaCari) + "$", "$options": "i"}}
			if namaCari == "" {
				lookupCabang = bson.M{"nama_cabang": ""}
			}
			if err := h.DB.Collection("cabang_lomba").FindOne(ctx, lookupCabang).Decode(&cb); err != nil {
				daftarGagal = append(daftarGagal, rowLabel+": cabang \""+r.CabangLomba+"\" tidak ditemukan")
				continue
			}
			cabangID = cb.ID
			cabangByName[r.CabangLomba] = cabangID
		}

		// ── Sekolah: akun sekolah memakai sekolahnya sendiri; admin mencari
		// atau membuat data sekolah berdasarkan nama ──
		var finalSekolahID primitive.ObjectID
		if user.SekolahID != nil {
			finalSekolahID = *user.SekolahID
			if r.AsalKabKota != "" {
				h.DB.Collection("sekolah").UpdateOne(ctx, bson.M{"_id": finalSekolahID}, bson.M{"$set": bson.M{"kabupaten_kota": r.AsalKabKota}})
			}
		} else if r.AsalSekolah != "" {
			if sid, ok := sekolahByName[r.AsalSekolah]; ok {
				finalSekolahID = sid
			} else {
				var s models.Sekolah
				if err := h.DB.Collection("sekolah").FindOne(ctx, bson.M{"nama_sekolah": r.AsalSekolah}).Decode(&s); err == nil {
					finalSekolahID = s.ID
					// Sekolah sudah ada: perbarui kabupaten kalau data di file
					// berbeda atau belum terisi.
					if r.AsalKabKota != "" && s.KabupatenKota != r.AsalKabKota {
						h.DB.Collection("sekolah").UpdateOne(ctx, bson.M{"_id": s.ID}, bson.M{"$set": bson.M{"kabupaten_kota": r.AsalKabKota}})
					}
				} else {
					newS := models.Sekolah{
						ID:            primitive.NewObjectID(),
						NamaSekolah:   r.AsalSekolah,
						Npsn:          "TMP-" + primitive.NewObjectID().Hex(), // default unik
						KabupatenKota: r.AsalKabKota,
					}
					if _, err := h.DB.Collection("sekolah").InsertOne(ctx, newS); err == nil {
						finalSekolahID = newS.ID
					} else {
						daftarGagal = append(daftarGagal, rowLabel+": gagal menyiapkan data sekolah")
						continue
					}
				}
				sekolahByName[r.AsalSekolah] = finalSekolahID
			}
		}

		// Kabupaten sekolah di-sinkronkan untuk semua kasus (akun sekolah,
		// sekolah sudah ada, maupun sekolah baru) selama file mengisinya.
		if r.AsalKabKota != "" && finalSekolahID != primitive.NilObjectID {
			h.DB.Collection("sekolah").UpdateOne(ctx, bson.M{"_id": finalSekolahID}, bson.M{"$set": bson.M{"kabupaten_kota": r.AsalKabKota}})
		}

		// ── NISN: kalau sudah ada, data baris ini DIPERBARUI (upsert) supaya
		// impor ulang file yang sama bisa mengisi kolom yang sebelumnya kosong
		// (NIK, NIP/NUPTK, no. sertifikat, kabupaten) dan mengubah status
		// "kurang_syarat" menjadi "menunggu" kembali bila data kini lengkap ──
		var existing models.Peserta
		existingErr := h.DB.Collection("peserta").FindOne(ctx, bson.M{"nisn": r.Nisn}).Decode(&existing)

		// ── Tanggal lahir & NIK (opsional) ──
		var tglLahir time.Time
		if r.TanggalLahir != "" {
			if t, ok := parseTanggal(r.TanggalLahir); ok {
				tglLahir = t
			}
		}

		nikEncrypted, err := h.Crypto.Encrypt(r.Nik)
		if err != nil {
			daftarGagal = append(daftarGagal, rowLabel+": gagal memproses NIK")
			continue
		}

		updatePelatih := func(pid primitive.ObjectID, nama, nip, hp, noSertif string) {
			pelatih := models.Pelatih{
				PesertaID:    pid,
				NamaLengkap:  nama,
				NipNuptk:     nip,
				NoHp:         hp,
				NoSertifikat: noSertif,
			}
			pelatih.StatusKelengkapan = pelatih.HitungKelengkapan()
			opts := options.Update().SetUpsert(true)
			if _, err := h.DB.Collection("pelatih").UpdateOne(ctx, bson.M{"peserta_id": pid}, bson.M{"$set": pelatih}, opts); err != nil {
				daftarGagal = append(daftarGagal, fmt.Sprintf("%s (NISN %s): gagal memperbarui pelatih", nama, pid.Hex()))
			}
		}

		if existingErr == nil {
			// ── Data sudah ada: perbarui hanya kolom yang tidak kosong di file ──
			setPeserta := bson.M{"updated_at": time.Now()}
			if r.NamaLengkap != "" {
				setPeserta["nama_lengkap"] = r.NamaLengkap
				existing.NamaLengkap = r.NamaLengkap
			}
			if r.Nik != "" {
				setPeserta["nik"] = nikEncrypted
				existing.Nik = nikEncrypted
			}
			if !tglLahir.IsZero() {
				setPeserta["tanggal_lahir"] = tglLahir
				existing.TanggalLahir = tglLahir
			}
			if r.JenisKelamin != "" {
				setPeserta["jenis_kelamin"] = r.JenisKelamin
				existing.JenisKelamin = r.JenisKelamin
			}
			if finalSekolahID != primitive.NilObjectID {
				setPeserta["sekolah_id"] = finalSekolahID
				existing.SekolahID = finalSekolahID
			}
			
			updatePelatih(existing.ID, r.PelatihNamaLengkap, r.PelatihNipNuptk, r.PelatihNoHp, r.PelatihNoSertifikat)

			// Kabupaten: kalau file tidak memuat kolom Asal Sekolah (sehingga
			// finalSekolahID kosong), pakai sekolah milik peserta yang ada.
			if r.AsalKabKota != "" {
				targetSekolah := finalSekolahID
				if targetSekolah == primitive.NilObjectID {
					targetSekolah = existing.SekolahID
				}
				if targetSekolah != primitive.NilObjectID {
					h.DB.Collection("sekolah").UpdateOne(ctx, bson.M{"_id": targetSekolah}, bson.M{"$set": bson.M{"kabupaten_kota": r.AsalKabKota}})
				}
			}

			// Cek kelengkapan
			isLengkap := existing.NamaLengkap != "" && existing.Nisn != "" && existing.Nik != "" &&
				!existing.TanggalLahir.IsZero() && existing.JenisKelamin != "" && existing.SekolahID != primitive.NilObjectID &&
				existing.CabangLombaID != primitive.NilObjectID &&
				r.PelatihNamaLengkap != "" && r.PelatihNipNuptk != "" &&
				r.PelatihNoHp != ""

			if !isLengkap {
				setPeserta["status_verifikasi"] = "kurang_syarat"
			} else {
				setPeserta["status_verifikasi"] = "menunggu"
			}

			if _, err := h.DB.Collection("peserta").UpdateOne(ctx, bson.M{"_id": existing.ID}, bson.M{"$set": setPeserta}); err != nil {
				daftarGagal = append(daftarGagal, rowLabel+": gagal memperbarui data peserta")
				continue
			}

			// ── AUTO CROSS-REFERENCE untuk data yang sudah ada (upsert) ──
			statusAwal := "menunggu"
			if s, ok := setPeserta["status_verifikasi"].(string); ok {
				statusAwal = s
			}
			var alasan string
			var kandidatRiwayat []gin.H

			if r.Nisn != "" {
				var rj models.RiwayatJuara
				if err := h.DB.Collection("riwayat_juara").FindOne(ctx, bson.M{"nisn": r.Nisn}).Decode(&rj); err == nil {
					statusAwal = "tidak_valid"
					alasan = fmt.Sprintf("NISN %s cocok dengan riwayat juara (juara %d, %s)", r.Nisn, rj.Tahun, rj.CabangLomba)
					kandidatRiwayat = append(kandidatRiwayat, gin.H{
						"nama": rj.NamaLengkap, "tahun": rj.Tahun, "cabang": rj.CabangLomba, "peringkat": rj.Peringkat,
					})
				}
			}

			if statusAwal != "tidak_valid" && r.NamaLengkap != "" {
				cur, err := h.DB.Collection("riwayat_juara").Find(ctx, bson.M{
					"nama_lengkap": bson.M{"$regex": "^" + regexp.QuoteMeta(r.NamaLengkap) + "$", "$options": "i"},
				})
				if err == nil {
					var matches []models.RiwayatJuara
					if cur.All(ctx, &matches) == nil && len(matches) > 0 {
						statusAwal = "perlu_verifikasi"
						if alasan == "" {
							alasan = fmt.Sprintf("Nama \"%s\" cocok dengan %d data riwayat juara", r.NamaLengkap, len(matches))
						}
						for _, m := range matches {
							kandidatRiwayat = append(kandidatRiwayat, gin.H{
								"nama": m.NamaLengkap, "nisn": m.Nisn, "tahun": m.Tahun, "cabang": m.CabangLomba, "peringkat": m.Peringkat,
							})
						}
					}
					cur.Close(ctx)
				}
			}

			if statusAwal != setPeserta["status_verifikasi"] {
				h.DB.Collection("peserta").UpdateOne(ctx, bson.M{"_id": existing.ID}, bson.M{"$set": bson.M{
					"status_verifikasi": statusAwal,
				}})
				if statusAwal == "tidak_valid" {
					autoTidakValid++
				} else if statusAwal == "perlu_verifikasi" {
					perluVerifikasiCount++
					detailPerluVerifikasi = append(detailPerluVerifikasi, gin.H{
						"peserta_id": existing.ID.Hex(),
						"nama":       r.NamaLengkap,
						"nisn":       r.Nisn,
						"alasan":     alasan,
						"kandidat":   kandidatRiwayat,
					})
				}
			}

			diperbarui++
			continue
		}

		isLengkap := r.NamaLengkap != "" && r.Nisn != "" && r.Nik != "" &&
			!tglLahir.IsZero() && r.JenisKelamin != "" && finalSekolahID != primitive.NilObjectID &&
			r.AsalKabKota != "" && cabangID != primitive.NilObjectID &&
			r.PelatihNamaLengkap != "" && r.PelatihNipNuptk != "" &&
			r.PelatihNoHp != ""

		statusVerif := "menunggu"
		if !isLengkap {
			statusVerif = "kurang_syarat"
		}

		peserta := models.Peserta{
			ID:               primitive.NewObjectID(),
			SekolahID:        finalSekolahID,
			CabangLombaID:    cabangID,
			NamaLengkap:      r.NamaLengkap,
			Nisn:             r.Nisn,
			Nik:              nikEncrypted,
			TanggalLahir:     tglLahir,
			JenisKelamin:     r.JenisKelamin,
			StatusVerifikasi: statusVerif,
			CreatedAt:        time.Now(),
		}

		if _, err := h.DB.Collection("peserta").InsertOne(ctx, peserta); err != nil {
			daftarGagal = append(daftarGagal, rowLabel+": gagal menyimpan peserta")
			continue
		}

		// ── Pelatih (opsional, dibikin hanya jika ada datanya) ──
		if r.PelatihNamaLengkap != "" || r.PelatihNoHp != "" || r.PelatihNipNuptk != "" || r.PelatihNoSertifikat != "" {
			pelatih := models.Pelatih{
				ID:          primitive.NewObjectID(),
				PesertaID:   peserta.ID,
				NamaLengkap: r.PelatihNamaLengkap,
				NipNuptk:    r.PelatihNipNuptk,
				NoHp:        r.PelatihNoHp,
				NoSertifikat: r.PelatihNoSertifikat,
			}
			pelatih.StatusKelengkapan = pelatih.HitungKelengkapan()
			if _, err := h.DB.Collection("pelatih").InsertOne(ctx, pelatih); err != nil {
				daftarGagal = append(daftarGagal, rowLabel+": peserta tersimpan tetapi gagal menyimpan pelatih")
			}
		}

		// ── AUTO CROSS-REFERENCE: cek riwayat_juara + duplikasi NIK ──
		statusAwal := statusVerif
		var alasan string
		var kandidatRiwayat []gin.H

		// 1) Cek riwayat_juara: NISN exact match
		if r.Nisn != "" {
			var rj models.RiwayatJuara
			if err := h.DB.Collection("riwayat_juara").FindOne(ctx, bson.M{"nisn": r.Nisn}).Decode(&rj); err == nil {
				statusAwal = "tidak_valid"
				alasan = fmt.Sprintf("NISN %s cocok dengan riwayat juara (juara %d, %s)", r.Nisn, rj.Tahun, rj.CabangLomba)
				kandidatRiwayat = append(kandidatRiwayat, gin.H{
					"nama": rj.NamaLengkap, "tahun": rj.Tahun, "cabang": rj.CabangLomba, "peringkat": rj.Peringkat,
				})
			}
		}

		// 2) Cek riwayat_juara: nama_lengkap match (jika belum ketemu via NISN)
		if statusAwal != "tidak_valid" && r.NamaLengkap != "" {
			cur, err := h.DB.Collection("riwayat_juara").Find(ctx, bson.M{
				"nama_lengkap": bson.M{"$regex": "^" + regexp.QuoteMeta(r.NamaLengkap) + "$", "$options": "i"},
			})
			if err == nil {
				var matches []models.RiwayatJuara
				if cur.All(ctx, &matches) == nil && len(matches) > 0 {
					statusAwal = "perlu_verifikasi"
					if alasan == "" {
						alasan = fmt.Sprintf("Nama \"%s\" cocok dengan %d data riwayat juara", r.NamaLengkap, len(matches))
					}
					for _, m := range matches {
						kandidatRiwayat = append(kandidatRiwayat, gin.H{
							"nama": m.NamaLengkap, "nisn": m.Nisn, "tahun": m.Tahun, "cabang": m.CabangLomba, "peringkat": m.Peringkat,
						})
					}
				}
				cur.Close(ctx)
			}
		}

		// 3) Cek duplikasi NIK pada peserta lain
		if r.Nik != "" && nikEncrypted != "" {
			var dup models.Peserta
			if err := h.DB.Collection("peserta").FindOne(ctx, bson.M{
				"nik": nikEncrypted,
				"_id": bson.M{"$ne": peserta.ID},
			}).Decode(&dup); err == nil {
				if statusAwal != "tidak_valid" {
					statusAwal = "perlu_verifikasi"
				}
				if alasan == "" {
					alasan = fmt.Sprintf("NIK cocok dengan peserta \"%s\" (NISN %s)", dup.NamaLengkap, dup.Nisn)
				} else {
					alasan += fmt.Sprintf("; NIK juga cocok dengan peserta \"%s\" (NISN %s)", dup.NamaLengkap, dup.Nisn)
				}
			}
		}

		// Update status berdasarkan hasil cross-reference
		if statusAwal != statusVerif {
			h.DB.Collection("peserta").UpdateOne(ctx, bson.M{"_id": peserta.ID}, bson.M{"$set": bson.M{
				"status_verifikasi": statusAwal,
			}})
			if statusAwal == "tidak_valid" {
				autoTidakValid++
			} else if statusAwal == "perlu_verifikasi" {
				perluVerifikasiCount++
				detailPerluVerifikasi = append(detailPerluVerifikasi, gin.H{
					"peserta_id": peserta.ID.Hex(),
					"nama":       r.NamaLengkap,
					"nisn":       r.Nisn,
					"alasan":     alasan,
					"kandidat":   kandidatRiwayat,
				})
			}
		} else {
			menungguCount++
		}

		berhasil++
	}

	pesan := fmt.Sprintf("Impor selesai. %d peserta baru ditambahkan, %d peserta diperbarui (NISN sudah ada).", berhasil, diperbarui)
	if autoTidakValid > 0 {
		pesan += fmt.Sprintf(" %d otomatis tidak valid.", autoTidakValid)
	}
	if perluVerifikasiCount > 0 {
		pesan += fmt.Sprintf(" %d perlu verifikasi.", perluVerifikasiCount)
	}
	if len(daftarGagal) > 0 {
		pesan += fmt.Sprintf(" %d baris dilewati.", len(daftarGagal))
	}

	response.Success(c, http.StatusOK, gin.H{
		"pesan":                   pesan,
		"berhasil":                berhasil,
		"diperbarui":              diperbarui,
		"gagal":                   daftarGagal,
		"auto_tidak_valid":        autoTidakValid,
		"perlu_verifikasi":        perluVerifikasiCount,
		"menunggu":                menungguCount,
		"detail_perlu_verifikasi": detailPerluVerifikasi,
	})
}
