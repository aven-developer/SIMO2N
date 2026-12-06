package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"o2sn-backend/internal/middleware"
	"o2sn-backend/internal/models"
	"o2sn-backend/internal/response"
	"o2sn-backend/internal/services"
)

type PertandinganReq struct {
	CabangLombaID string `json:"cabang_lomba_id" binding:"required"`
	Babak         string `json:"babak" binding:"required"`
	NomorMatch    int    `json:"nomor_match" binding:"required"`
	Peserta1ID    string `json:"peserta1_id"`
	Peserta2ID    string `json:"peserta2_id"`
}

// pertandinganPipeline — agregasi peserta penuh (peserta1, peserta2, pemenang)
// untuk koleksi pertandingan. argumen `statusFilter` bila diisi membatasi
// dokumen yang dikembalikan (mis. juri hanya melihat menunggu/berlangsung).
func pertandinganPipeline(cabangID primitive.ObjectID, statuses []string) []bson.M {
	match := bson.M{"cabang_lomba_id": cabangID}
	if len(statuses) > 0 {
		match["status"] = bson.M{"$in": statuses}
	}
	return []bson.M{
		{"$match": match},
		{"$lookup": bson.M{
			"from": "peserta", "localField": "peserta1_id",
			"foreignField": "_id", "as": "peserta1",
		}},
		{"$unwind": bson.M{"path": "$peserta1", "preserveNullAndEmptyArrays": true}},
		{"$lookup": bson.M{
			"from": "peserta", "localField": "peserta2_id",
			"foreignField": "_id", "as": "peserta2",
		}},
		{"$unwind": bson.M{"path": "$peserta2", "preserveNullAndEmptyArrays": true}},
		{"$lookup": bson.M{
			"from": "peserta", "localField": "pemenang_id",
			"foreignField": "_id", "as": "pemenang",
		}},
		{"$unwind": bson.M{"path": "$pemenang", "preserveNullAndEmptyArrays": true}},
		{"$addFields": bson.M{
			"babak_urutan": bson.M{"$switch": bson.M{
				"branches": []bson.M{
					{"case": bson.M{"$eq": []interface{}{"$babak", "Penyisihan"}}, "then": 7},
					{"case": bson.M{"$eq": []interface{}{"$babak", "64 Besar"}}, "then": 6},
					{"case": bson.M{"$eq": []interface{}{"$babak", "32 Besar"}}, "then": 5},
					{"case": bson.M{"$eq": []interface{}{"$babak", "16 Besar"}}, "then": 4},
					{"case": bson.M{"$eq": []interface{}{"$babak", "Perempat Final"}}, "then": 3},
					{"case": bson.M{"$eq": []interface{}{"$babak", "Semifinal"}}, "then": 2},
					{"case": bson.M{"$eq": []interface{}{"$babak", "Final"}}, "then": 1},
				},
				"default": 0,
			}},
		}},
		{"$sort": bson.M{"babak_urutan": -1, "nomor_bagan": 1}},
	}
}

func (h *Handler) GetPertandingan(c *gin.Context) {
	cabangIDHex := c.Query("cabang_lomba_id")
	if cabangIDHex == "" {
		response.Error(c, http.StatusBadRequest, "cabang_lomba_id diperlukan", nil)
		return
	}
	cabangID, err := primitive.ObjectIDFromHex(cabangIDHex)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID cabang lomba tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	cursor, err := h.DB.Collection("pertandingan").Aggregate(ctx, pertandinganPipeline(cabangID, nil))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat pertandingan", err.Error())
		return
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal parse pertandingan", err.Error())
		return
	}
	if results == nil {
		results = []bson.M{}
	}
	response.Success(c, http.StatusOK, gin.H{"data": results})
}

func (h *Handler) GetPertandinganJuri(c *gin.Context) {
	cabangIDHex := c.Query("cabang_lomba_id")
	if cabangIDHex == "" {
		response.Error(c, http.StatusBadRequest, "cabang_lomba_id diperlukan", nil)
		return
	}
	cabangID, err := primitive.ObjectIDFromHex(cabangIDHex)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID cabang lomba tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	pipeline := pertandinganPipeline(cabangID, nil)

	// Bila view=bagan, tampilkan SEMUA pertandingan (termasuk slot kosong babak
	// selanjutnya) agar halaman Bagan Turnamen bisa dirender lengkap.
	// Jika tidak, filter hanya pertandingan yang siap dinilai / sudah selesai.
	if c.Query("view") != "bagan" {
		pipeline[0]["$match"] = bson.M{
			"cabang_lomba_id": cabangID,
			"$or": []bson.M{
				{
					// Pertandingan normal (kedua slot terisi)
					"status":      bson.M{"$in": []string{services.StatusMenunggu, services.StatusBerlangsung, services.StatusSelesai}},
					"peserta1_id": bson.M{"$ne": nil},
					"peserta2_id": bson.M{"$ne": nil},
				},
				{
					// Pertandingan BYE (hanya satu peserta, otomatis menang)
					"status":      services.StatusBye,
					"peserta1_id": bson.M{"$ne": nil},
				},
			},
		}
	}

	cursor, err := h.DB.Collection("pertandingan").Aggregate(ctx, pipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat antrian pertandingan", err.Error())
		return
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal parse pertandingan", err.Error())
		return
	}
	if results == nil {
		results = []bson.M{}
	}

	// babak_list — seluruh babak bagan (termasuk yang belum punya pertandingan
	// siap-dinilai) agar dropdown juri menampilkan dari babak awal sampai Final.
	// Diurutkan dari babak tersibuk (paling awal) → Final.
	babakList := []string{}
	babakCursor, err := h.DB.Collection("pertandingan").Aggregate(ctx, []bson.M{
		{"$match": bson.M{"cabang_lomba_id": cabangID}},
		{"$group": bson.M{"_id": "$babak", "maxNb": bson.M{"$max": "$nomor_bagan"}}},
		{"$sort": bson.M{"maxNb": -1}},
	})
	if err == nil {
		var babakAgg []bson.M
		babakCursor.All(ctx, &babakAgg)
		babakCursor.Close(ctx)
		for _, b := range babakAgg {
			if n, ok := b["_id"].(string); ok && n != "" {
				babakList = append(babakList, n)
			}
		}
	}
	// Fallback: bila dokumen pertandingan masih kosong (bagan belum digenerate),
	// gunakan babak yang muncul di antrian (jika ada).
	if len(babakList) == 0 {
		seen := map[string]bool{}
		for _, r := range results {
			if n, ok := r["babak"].(string); ok && n != "" && !seen[n] {
				seen[n] = true
				babakList = append(babakList, n)
			}
		}
	}

	response.Success(c, http.StatusOK, gin.H{"data": results, "babak_list": babakList})
}

// GenerateBaganReq — body untuk generate ulang bagan.
type GenerateBaganReq struct {
	CabangLombaID string `json:"cabang_lomba_id" binding:"required"`
	Seed          string `json:"seed"` // "abjad" (default) | "acak"
}

// GenerateBagan — POST /admin/bagin/generate
// Membuat bagan turnamen dari peserta VALID. Ditolak bila sudah ada
// pertandingan selesai (mencegah bagan berubah di tengah turnamen).
func (h *Handler) GenerateBagan(c *gin.Context) {
	user := middleware.CurrentUser(c)
	var req GenerateBaganReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}
	cabangID, err := primitive.ObjectIDFromHex(req.CabangLombaID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "cabang_lomba_id tidak valid.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()

	// Guard: jangan izinkan generate ulang jika ada yang sudah selesai.
	selesai, err := h.DB.Collection("pertandingan").CountDocuments(ctx, bson.M{
		"cabang_lomba_id": cabangID, "status": services.StatusSelesai,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memeriksa bagan.", err.Error())
		return
	}
	if selesai > 0 {
		response.Error(c, http.StatusConflict,
			"Bagan tidak bisa di-generate ulang karena sudah ada pertandingan yang selesai.", nil)
		return
	}

	res, err := h.Bagan.Generate(ctx, cabangID, req.Seed)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrTidakAdaPeserta):
			response.Error(c, http.StatusUnprocessableEntity, "Belum ada peserta VALID di cabang ini.", nil)
		case errors.Is(err, services.ErrSatuPeserta):
			// Bagian F: 1 peserta → otomatis Juara 1, tanpa bagan.
			response.Success(c, http.StatusOK, gin.H{
				"pesan":   "Hanya 1 peserta VALID — otomatis menjadi Juara 1 tanpa bagan.",
				"data":    nil,
				"mode":    "langsung_juara",
				"generate": false,
			})
		default:
			response.Error(c, http.StatusInternalServerError, "Gagal generate bagan.", err.Error())
		}
		return
	}

	response.Success(c, http.StatusOK, gin.H{
		"message":   "Bagan berhasil di-generate.",
		"data":      res,
		"generate":  true,
		"oleh":      user.ID.Hex(),
	})
}

// SimpanPertandingan — POST /admin/pertandingan
// Override pasangan MANUAL khusus panitia (reschedule/WO), dicatat ke
// LogPerubahan. Jika salah satu slot kosong → otomatis BYE bagi yang terisi.
func (h *Handler) SimpanPertandingan(c *gin.Context) {
	user := middleware.CurrentUser(c)
	var req PertandinganReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid", err.Error())
		return
	}
	cabangID, _ := primitive.ObjectIDFromHex(req.CabangLombaID)

	var p1, p2 *primitive.ObjectID
	if req.Peserta1ID != "" {
		if oid, err := primitive.ObjectIDFromHex(req.Peserta1ID); err == nil {
			p1 = &oid
		}
	}
	if req.Peserta2ID != "" {
		if oid, err := primitive.ObjectIDFromHex(req.Peserta2ID); err == nil {
			p2 = &oid
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	now := time.Now()
	status := services.StatusMenunggu
	var pemenang *primitive.ObjectID
	var riwayat []models.RiwayatBye
	if p1 != nil && p2 == nil {
		status = services.StatusBye
		pemenang = p1
		riwayat = []models.RiwayatBye{{
			PesertaID: *p1,
			Babak:     req.Babak,
			Alasan:    "BYE manual oleh panitia (override pasangan)",
			Pada:      now,
		}}
	} else if p2 != nil && p1 == nil {
		status = services.StatusBye
		pemenang = p2
		riwayat = []models.RiwayatBye{{
			PesertaID: *p2,
			Babak:     req.Babak,
			Alasan:    "BYE manual oleh panitia (override pasangan)",
			Pada:      now,
		}}
	}

	filter := bson.M{
		"cabang_lomba_id": cabangID,
		"babak":           req.Babak,
		"$or": []bson.M{
			{"nomor_bagan": req.NomorMatch},
			{"nomor_match": req.NomorMatch},
		},
	}
	_, err := h.DB.Collection("pertandingan").UpdateOne(ctx, filter, bson.M{
		"$set": bson.M{
			"peserta1_id": p1,
			"peserta2_id": p2,
			"pemenang_id": pemenang,
			"status":      status,
			"riwayat_bye": riwayat,
			"log_perubahan": []models.LogPerubahan{{
				Oleh:       user.ID,
				Keterangan: "Override pasangan manual oleh panitia (babak " + req.Babak + ")",
				Pada:       now,
			}},
			"updated_at": now,
		},
		"$setOnInsert": bson.M{"created_at": now},
	}, options.Update().SetUpsert(true))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan pertandingan", err.Error())
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "Pertandingan berhasil disimpan (override panitia)", "status": status})
}

// SwapByeReq — request untuk menukar peserta BYE.
type SwapByeReq struct {
	MatchID  string `json:"match_id" binding:"required"`
	PesertaID string `json:"peserta_id" binding:"required"`
}

// SwapBye — PUT /admin/pertandingan/swap-bye
// Menukar peserta yang mendapatkan BYE di suatu pertandingan.
func (h *Handler) SwapBye(c *gin.Context) {
	user := middleware.CurrentUser(c)
	var req SwapByeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid", err.Error())
		return
	}

	matchID, err := primitive.ObjectIDFromHex(req.MatchID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID pertandingan tidak valid", nil)
		return
	}
	pesertaID, err := primitive.ObjectIDFromHex(req.PesertaID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID peserta tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := h.Bagan.SwapBye(ctx, matchID, pesertaID); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengubah BYE", err.Error())
		return
	}

	// Logging manual action
	h.DB.Collection("log_aktivitas").InsertOne(ctx, bson.M{
		"oleh":       user.ID,
		"aksi":       "SWAP_BYE",
		"keterangan": "Menukar BYE ke peserta ID: " + req.PesertaID + " pada pertandingan ID: " + req.MatchID,
		"pada":       time.Now(),
	})

	response.Success(c, http.StatusOK, gin.H{"message": "BYE berhasil diubah"})
}

// penilaianPesertaBabak — penilaian terbaru seorang peserta pada babak
// tertentu (apa pun jurinya), atau nil bila belum dinilai.
func (h *Handler) penilaianPesertaBabak(ctx context.Context, pesertaID primitive.ObjectID, babak string) (*models.Penilaian, error) {
	var pen models.Penilaian
	err := h.DB.Collection("penilaian").FindOne(ctx, bson.M{
		"peserta_id": pesertaID,
		"babak":      babak,
	}, options.FindOne().SetSort(bson.D{{Key: "dinilai_pada", Value: -1}})).Decode(&pen)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &pen, nil
}

// cabangBerbasisWaktu — true bila cabang punya aspek bertipe "waktu"
// (semisal Atletik: Catatan Waktu). Pada cabang seperti itu pemenang head-to-head
// adalah yang total nilainya LEBIH KECIL (waktu lebih cepat), kebalikan dari
// cabang poin seperti Bulu Tangkis.
func (h *Handler) cabangBerbasisWaktu(ctx context.Context, cabangID primitive.ObjectID) (bool, error) {
	n, err := h.DB.Collection("aspek_penilaian").CountDocuments(ctx, bson.M{
		"cabang_lomba_id": cabangID,
		"tipe_input":      "waktu",
	})
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// tentukanPemenang — aturan menang/kalah head-to-head:
//   - status khusus (WO/DNS/DNF/DQ/RET/dll) → lawan menang;
//   - keduanya WO → belum ada pemenang (perlu intervensi panitia);
//   - cabang poin: total nilai lebih tinggi menang (Bulu Tangkis: game menang);
//   - cabang waktu (Atletik): total nilai lebih kecil menang;
//   - seri → belum ada pemenang.
func tentukanPemenang(p1, p2 *models.Penilaian, nilaiKecilMenang bool) *primitive.ObjectID {
	if p1 == nil || p2 == nil {
		return nil
	}
	k1 := services.IsStatusKhususKalah(p1.StatusKhusus)
	k2 := services.IsStatusKhususKalah(p2.StatusKhusus)
	if k1 && k2 {
		return nil
	}
	if k1 {
		id := p2.PesertaID
		return &id
	}
	if k2 {
		id := p1.PesertaID
		return &id
	}
	lebihBaik := func(a float64, b float64) bool {
		if nilaiKecilMenang {
			return a < b
		}
		return a > b
	}
	if lebihBaik(p1.TotalNilai, p2.TotalNilai) {
		id := p1.PesertaID
		return &id
	}
	if lebihBaik(p2.TotalNilai, p1.TotalNilai) {
		id := p2.PesertaID
		return &id
	}
	return nil
}

// aspekKategoriMap — peta id-aspek → kategori (Panjat Tebing: speed/lead).
func (h *Handler) aspekKategoriMap(ctx context.Context, cabangID primitive.ObjectID) (map[string]string, error) {
	cur, err := h.DB.Collection("aspek_penilaian").Find(ctx, bson.M{"cabang_lomba_id": cabangID})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var list []models.AspekPenilaian
	if err := cur.All(ctx, &list); err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, a := range list {
		if a.Kategori != "" {
			m[a.ID.Hex()] = a.Kategori
		}
	}
	return m, nil
}

// nilaiKunciPanjat — nilai penentu untuk tampilan skor: speed bila ada,
// lalu lead; fallback total_nilai. Untuk cabang non-panjat hasilnya = total.
func nilaiKunciPanjat(p *models.Penilaian, katMap map[string]string) float64 {
	if p == nil {
		return 0
	}
	for _, kat := range []string{"speed", "lead"} {
		for _, na := range p.NilaiPerAspek {
			if katMap[na.AspekID.Hex()] == kat && na.NilaiNum > 0 {
				return na.NilaiNum
			}
		}
	}
	return p.TotalNilai
}

// tentukanPemenangPanjat — Panjat Tebing: kunci per kategori.
// Bila kedua peserta punya nilai Speed → waktu tercepat menang; bila
// keduanya punya nilai Lead → hold terbanyak menang; fallback ke total
// (kecil menang, karena cabang punya aspek waktu).
func tentukanPemenangPanjat(p1, p2 *models.Penilaian, katMap map[string]string) *primitive.ObjectID {
	if p1 == nil || p2 == nil {
		return nil
	}
	k1 := services.IsStatusKhususKalah(p1.StatusKhusus)
	k2 := services.IsStatusKhususKalah(p2.StatusKhusus)
	if k1 && k2 {
		return nil
	}
	if k1 {
		id := p2.PesertaID
		return &id
	}
	if k2 {
		id := p1.PesertaID
		return &id
	}
	nilaiKategori := func(p *models.Penilaian, kat string) (float64, bool) {
		for _, na := range p.NilaiPerAspek {
			if katMap[na.AspekID.Hex()] == kat {
				return na.NilaiNum, true
			}
		}
		return 0, false
	}
	s1, hasS1 := nilaiKategori(p1, "speed")
	s2, hasS2 := nilaiKategori(p2, "speed")
	if hasS1 && hasS2 && s1 > 0 && s2 > 0 {
		if s1 < s2 {
			id := p1.PesertaID
			return &id
		}
		if s2 < s1 {
			id := p2.PesertaID
			return &id
		}
	}
	l1, hasL1 := nilaiKategori(p1, "lead")
	l2, hasL2 := nilaiKategori(p2, "lead")
	if hasL1 && hasL2 && (l1 > 0 || l2 > 0) {
		if l1 > l2 {
			id := p1.PesertaID
			return &id
		}
		if l2 > l1 {
			id := p2.PesertaID
			return &id
		}
	}
	if p1.TotalNilai < p2.TotalNilai {
		id := p1.PesertaID
		return &id
	}
	if p2.TotalNilai < p1.TotalNilai {
		id := p2.PesertaID
		return &id
	}
	return nil
}

// ProsesPemenangDariPenilaian — Bagian D: dipanggil setiap kali juri
// menyimpan nilai. Bila kedua peserta dalam pertandingan sudah dinilai,
// tentukan pemenangnya, tandai pertandingan "selesai", lalu majukan ke babak
// berikutnya (Bagian C) — termasuk bila salah satunya WO/DNS/dll.
func (h *Handler) ProsesPemenangDariPenilaian(ctx context.Context, pesertaID primitive.ObjectID, babak string, dinilaiOleh primitive.ObjectID) error {
	cur, err := h.DB.Collection("pertandingan").Find(ctx, bson.M{
		"babak": babak,
		"$or": []bson.M{
			{"peserta1_id": pesertaID},
			{"peserta2_id": pesertaID},
		},
	})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)

	var matches []models.Pertandingan
	if err := cur.All(ctx, &matches); err != nil {
		return err
	}

	nilaiKecilMenang := false
	var katMap map[string]string
	for _, m := range matches {
		if m.CabangLombaID != primitive.NilObjectID {
			berbasisWaktu, err := h.cabangBerbasisWaktu(ctx, m.CabangLombaID)
			if err == nil {
				nilaiKecilMenang = berbasisWaktu
			}
			km, errKat := h.aspekKategoriMap(ctx, m.CabangLombaID)
			if errKat == nil {
				katMap = km
			}
			break
		}
	}

	for _, m := range matches {
		if m.Peserta1ID == nil || m.Peserta2ID == nil {
			continue // pertandingan BYE — otomatis, tanpa penilaian juri
		}
		pen1, err1 := h.penilaianPesertaBabak(ctx, *m.Peserta1ID, babak)
		pen2, err2 := h.penilaianPesertaBabak(ctx, *m.Peserta2ID, babak)
		if err1 != nil || err2 != nil {
			return nil
		}
		if pen1 == nil || pen2 == nil {
			continue // masih menunggu nilai lawan
		}
		var winner *primitive.ObjectID
		if len(katMap) > 0 {
			winner = tentukanPemenangPanjat(pen1, pen2, katMap)
		} else {
			winner = tentukanPemenang(pen1, pen2, nilaiKecilMenang)
		}
		if winner == nil {
			continue // seri — biarkan menunggu keputusan panitia
		}

		sudahSelesai := m.Status == services.StatusSelesai

		now := time.Now()
		if _, err := h.DB.Collection("pertandingan").UpdateOne(ctx, bson.M{"_id": m.ID}, bson.M{"$set": bson.M{
			"status":         services.StatusSelesai,
			"pemenang_id":    winner,
			"hasil_penilaian": bson.M{
				"total_1":           pen1.TotalNilai,
				"total_2":           pen2.TotalNilai,
				"nilai_kunci_1":     nilaiKunciPanjat(pen1, katMap),
				"nilai_kunci_2":     nilaiKunciPanjat(pen2, katMap),
				"status_khusus_1":   pen1.StatusKhusus,
				"status_khusus_2":   pen2.StatusKhusus,
				"catatan_tie_break": pen1.CatatanTieBreak,
			},
			"dinilai_oleh": dinilaiOleh,
			"dinilai_pada": now,
			"updated_at":   now,
		}}); err != nil {
			return err
		}

		if sudahSelesai {
			// Koreksi juri: nilai diubah setelah match selesai. Bila pemenang
			// berubah, ganti peserta lama di slot babak berikutnya dengan
			// pemenang baru (koreksi menyebar ke bawah).
			if m.PemenangID != nil && *m.PemenangID != *winner {
				if err := h.Bagan.GantiPemenangLanjut(ctx, m.ID, m.PemenangID, winner); err != nil {
					return err
				}
			}
		} else {
			// Bagian C: pemenang otomatis naik ke babak berikutnya.
			if err := h.Bagan.ProsesPemenang(ctx, m.ID); err != nil {
				return err
			}
		}
	}

	// Bagian B: verifikasi integritas bagan setelah advance (format pangkat-2,
	// tiap babak setengah, nol peserta hilang). Error dikembalikan — pemanggil
	// (PenilaianStore) mencatatnya tanpa menggagalkan simpan nilai.
	if len(matches) > 0 {
		if err := h.Bagan.ValidasiBagan(ctx, matches[0].CabangLombaID); err != nil {
			return err
		}
	}
	return nil
}