package handlers

import (
	"context"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"o2sn-backend/internal/middleware"
	"o2sn-backend/internal/models"
	"o2sn-backend/internal/response"
)

type cekRiwayatJuaraRequest struct {
	Nisn         string `json:"nisn"`
	NamaLengkap  string `json:"nama_lengkap" binding:"required"`
	TanggalLahir string `json:"tanggal_lahir" binding:"required"`
	CabangLomba  string `json:"cabang_lomba"`
}

// CekRiwayatJuara — POST /api/v1/verifikasi/cek-riwayat-juara —
// padanan VerifikasiController::cekRiwayatJuara().
//
// Strategi matching bertingkat, identik dengan versi Laravel:
//  1. NISN exact match -> confidence tinggi
//  2. Nama (like) + tanggal lahir exact -> confidence tinggi
//  3. Nama mirip tapi tanggal lahir beda -> ambigu, PERLU_REVIEW_MANUAL
//  4. Tidak ada kandidat sama sekali -> VALID
func (h *Handler) CekRiwayatJuara(c *gin.Context) {
	var req cekRiwayatJuaraRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	coll := h.DB.Collection("riwayat_juara")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if req.Nisn != "" {
		var match models.RiwayatJuara
		if err := coll.FindOne(ctx, bson.M{"nisn": req.Nisn}).Decode(&match); err == nil {
			respondDitemukan(c, &match)
			return
		}
	}

	cursor, err := coll.Find(ctx, bson.M{"nama_lengkap": bson.M{"$regex": regexp.QuoteMeta(req.NamaLengkap), "$options": "i"}})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memeriksa riwayat juara.", nil)
		return
	}
	defer cursor.Close(ctx)

	var kandidat []models.RiwayatJuara
	if err := cursor.All(ctx, &kandidat); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memeriksa riwayat juara.", nil)
		return
	}

	for i := range kandidat {
		if kandidat[i].TanggalLahir != nil && kandidat[i].TanggalLahir.Format("2006-01-02") == req.TanggalLahir {
			respondDitemukan(c, &kandidat[i])
			return
		}
	}

	if len(kandidat) > 0 {
		list := make([]gin.H, 0, len(kandidat))
		for _, k := range kandidat {
			var tgl string
			if k.TanggalLahir != nil {
				tgl = k.TanggalLahir.Format("2006-01-02")
			}
			list = append(list, gin.H{
				"nama_lengkap":  k.NamaLengkap,
				"tanggal_lahir": tgl,
				"tahun_juara":   k.Tahun,
				"cabang_lomba":  k.CabangLomba,
			})
		}
		response.Success(c, http.StatusOK, gin.H{
			"status":            "ambiguous",
			"pesan":             "Ditemukan lebih dari satu kandidat dengan nama serupa, perlu verifikasi manual admin.",
			"kandidat":          list,
			"hasil_verifikasi":  "perlu_verifikasi",
		})
		return
	}

	response.Success(c, http.StatusOK, gin.H{
		"ditemukan":         false,
		"pesan":             "Tidak ada riwayat juara O2SN nasional/internasional atas nama peserta ini.",
		"hasil_verifikasi":  "VALID",
	})
}

func respondDitemukan(c *gin.Context, match *models.RiwayatJuara) {
	response.Success(c, http.StatusOK, gin.H{
		"ditemukan":        true,
		"pesan":            "Peserta pernah tercatat juara O2SN.",
		"hasil_verifikasi": "perlu_verifikasi",
		"detail_riwayat": gin.H{
			"tingkat":      strings.ToUpper(match.Tingkat[:1]) + match.Tingkat[1:],
			"tahun":        match.Tahun,
			"cabang_lomba": match.CabangLomba,
			"peringkat":    match.Peringkat,
			"sumber_data":  match.SumberData,
		},
	})
}

type finalisasiRequest struct {
	HasilRiwayatJuara string `json:"hasil_riwayat_juara" binding:"required,oneof=valid tidak_valid perlu_verifikasi kurang_syarat"`
	Catatan           string `json:"catatan"`
}

// Finalisasi — POST /api/v1/verifikasi/{peserta}/finalisasi —
// padanan VerifikasiController::finalisasi().
func (h *Handler) Finalisasi(c *gin.Context) {
	pesertaID, ok := parseObjectIDParam(c, "peserta")
	if !ok {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}

	var req finalisasiRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	var peserta models.Peserta
	if err := h.DB.Collection("peserta").FindOne(ctx, bson.M{"_id": pesertaID}).Decode(&peserta); err != nil {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}

	if peserta.StatusVerifikasi == "kurang_syarat" {
		response.Error(c, http.StatusUnprocessableEntity, "Data peserta belum lengkap (Kurang Syarat).", nil)
		return
	}

	var pelatih models.Pelatih
	hasilKelengkapanPelatih := "belum_valid"
	if err := h.DB.Collection("pelatih").FindOne(ctx, bson.M{"peserta_id": pesertaID}).Decode(&pelatih); err == nil {
		if pelatih.HitungKelengkapan() {
			hasilKelengkapanPelatih = "valid"
		}
	}

	var statusAkhir string
	switch {
	case req.HasilRiwayatJuara == "tidak_valid":
		statusAkhir = "tidak_valid"
	case req.HasilRiwayatJuara == "perlu_verifikasi":
		statusAkhir = "perlu_verifikasi"
	case req.HasilRiwayatJuara == "kurang_syarat" || hasilKelengkapanPelatih == "belum_valid":
		statusAkhir = "kurang_syarat"
	default:
		statusAkhir = "valid"
	}

	user := middleware.CurrentUser(c)

	// DB::transaction() versi Laravel — di Mongo hanya berfungsi kalau
	// deployment berjalan sebagai replica set (default di MongoDB Atlas).
	// Untuk instance standalone lokal, transaksi multi-dokumen tidak
	// didukung; kalau session gagal dibuat/di-commit, catat error tapi
	// tetap coba jalankan operasinya secara berurutan sebagai fallback.
	session, sessErr := h.DB.Client().StartSession()
	runOps := func(sc context.Context) error {
		// ── Audit: simpan siapa yang memverifikasi dan kapan ──
		now := time.Now()
		if _, err := h.DB.Collection("peserta").UpdateOne(sc, bson.M{"_id": pesertaID}, bson.M{"$set": bson.M{
			"status_verifikasi":  statusAkhir,
			"verification_notes": req.Catatan,
			"diverifikasi_oleh": user.ID,
			"diverifikasi_pada": now,
		}}); err != nil {
			return err
		}
		log := models.VerifikasiLog{
			PesertaID:               pesertaID,
			DiverifikasiOleh:        user.ID,
			HasilRiwayatJuara:       req.HasilRiwayatJuara,
			HasilKelengkapanPelatih: hasilKelengkapanPelatih,
			StatusAkhir:             statusAkhir,
			Catatan:                 req.Catatan,
			CreatedAt:               time.Now(),
		}
		_, err := h.DB.Collection("verifikasi_logs").InsertOne(sc, log)
		return err
	}

	var txErr error
	if sessErr == nil {
		defer session.EndSession(ctx)
		_, txErr = session.WithTransaction(ctx, func(sc mongo.SessionContext) (any, error) {
			return nil, runOps(sc)
		})
		// Jika transaksi gagal (misalnya MongoDB standalone), fallback ke operasi berurutan.
		if txErr != nil {
			txErr = runOps(ctx)
		}
	} else {
		txErr = runOps(ctx)
	}
	if txErr != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan hasil verifikasi.", nil)
		return
	}

	// Kirim notifikasi FCM ke operator sekolah pemilik peserta ini.
	cursor, err := h.DB.Collection("users").Find(ctx, bson.M{"sekolah_id": peserta.SekolahID, "role": "sekolah"})
	if err == nil {
		var operators []models.User
		if cursor.All(ctx, &operators) == nil {
			for i := range operators {
				h.Fcm.NotifikasiStatusVerifikasi(ctx, &operators[i], peserta.NamaLengkap, statusAkhir)
			}
		}
	}

	// ── Audit Log: catat aksi verifikasi ke server log ──
	log.Printf("[AUDIT] Verifikasi peserta=%s oleh user=%s (role=%s), hasil=%s",
		pesertaID.Hex(), user.ID.Hex(), user.Role, statusAkhir)

	response.Success(c, http.StatusOK, gin.H{
		"pesan":        "Verifikasi selesai disimpan.",
		"status_akhir": statusAkhir,
	})
}
