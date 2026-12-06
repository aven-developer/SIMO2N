package handlers

import (
	"context"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"o2sn-backend/internal/middleware"
	"o2sn-backend/internal/models"
	"o2sn-backend/internal/response"
)

// AspekPenilaianIndex — GET /juri/aspek-penilaian?cabang_lomba_id=xxx
// Mengembalikan daftar aspek penilaian untuk cabang lomba tertentu.
func (h *Handler) AspekPenilaianIndex(c *gin.Context) {
	cabangIDHex := c.Query("cabang_lomba_id")
	if cabangIDHex == "" {
		response.Error(c, http.StatusBadRequest, "cabang_lomba_id wajib diisi.", nil)
		return
	}
	cabangID, err := primitive.ObjectIDFromHex(cabangIDHex)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "cabang_lomba_id tidak valid.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// Selalu ambil data terbaru (jangan di-cache browser) karena urutan aspek
	// bisa diubah admin.
	c.Header("Cache-Control", "no-store")

	opts := options.Find().SetSort(bson.D{{Key: "urutan", Value: 1}})
	cursor, err := h.DB.Collection("aspek_penilaian").Find(ctx, bson.M{"cabang_lomba_id": cabangID}, opts)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil aspek penilaian.", nil)
		return
	}
	defer cursor.Close(ctx)

	var aspek []models.AspekPenilaian
	if err = cursor.All(ctx, &aspek); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memproses aspek.", nil)
		return
	}
	if aspek == nil {
		aspek = []models.AspekPenilaian{}
	}

	response.Success(c, http.StatusOK, gin.H{"data": aspek})
}

// PenilaianStore — POST /juri/penilaian/:peserta
// Juri menyimpan nilai parametrik untuk seorang peserta.
func (h *Handler) PenilaianStore(c *gin.Context) {
	// ── Cek pengaturan: akses penilaian harus dibuka ──
	ctxPeng, cancelPeng := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancelPeng()
	pengaturan := h.AmbilPengaturan(ctxPeng)
	if !pengaturan.AksesPenilaianJuri {
		response.Error(c, http.StatusForbidden, "Penilaian belum dibuka oleh panitia.", nil)
		return
	}

	user := middleware.CurrentUser(c)
	pesertaIDHex := c.Param("peserta")
	pesertaID, err := primitive.ObjectIDFromHex(pesertaIDHex)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID Peserta tidak valid.", nil)
		return
	}

	var req struct {
		Babak           string      `json:"babak"`
		NilaiPerAspek   []struct {
			AspekID  string      `json:"aspek_id"`
			NilaiRaw interface{} `json:"nilai_raw"`
		} `json:"nilai_per_aspek" binding:"required"`
		Bonus           float64 `json:"bonus"`
		StatusKhusus    string  `json:"status_khusus"`
		CatatanTieBreak string  `json:"catatan_tie_break"`
		Catatan         string  `json:"catatan"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// Pastikan peserta ada di database (semua status boleh dinilai)
	var peserta models.Peserta
	if err := h.DB.Collection("peserta").FindOne(ctx, bson.M{"_id": pesertaID}).Decode(&peserta); err != nil {
		response.Error(c, http.StatusNotFound, "Peserta tidak ditemukan.", nil)
		return
	}

	// Ambil aspek penilaian untuk cabang ini
	aspekCursor, err := h.DB.Collection("aspek_penilaian").Find(ctx, bson.M{"cabang_lomba_id": peserta.CabangLombaID}, options.Find().SetSort(bson.D{{Key: "urutan", Value: 1}}))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil aspek.", nil)
		return
	}
	defer aspekCursor.Close(ctx)

	var aspekList []models.AspekPenilaian
	aspekCursor.All(ctx, &aspekList)

	aspekMap := map[string]models.AspekPenilaian{}
	for _, a := range aspekList {
		aspekMap[a.ID.Hex()] = a
	}

	// Proses nilai per aspek
	nilaiPerAspek := make([]models.NilaiAspek, 0, len(req.NilaiPerAspek))
	totalNilai := 0.0
	allZeroBobot := true

	for _, item := range req.NilaiPerAspek {
		aspek, ok := aspekMap[item.AspekID]
		if !ok {
			continue
		}

		var nilaiNum float64
		switch v := item.NilaiRaw.(type) {
		case float64:
			nilaiNum = v
		case string:
			// Untuk tipe waktu (mm:ss.ms), parse menjadi detik
			nilaiNum = parseWaktuKeDetik(v)
		}

		nilaiPerAspek = append(nilaiPerAspek, models.NilaiAspek{
			AspekID:   aspek.ID,
			NamaAspek: aspek.NamaAspek,
			NilaiRaw:  item.NilaiRaw,
			NilaiNum:  nilaiNum,
			Bobot:     aspek.BobotPersen,
		})

		// Hitung total berbobot (hanya untuk aspek yang punya bobot)
		if aspek.BobotPersen > 0 {
			totalNilai += nilaiNum * aspek.BobotPersen / 100.0
			allZeroBobot = false
		}
	}

	// Guard: tidak ada aspek yang dikenali (mis. aspek_id salah/kosong) →
	// tolak agar tidak menyimpan dokumen penilaian total=0 yang bisa
	// memengaruhi penentuan pemenang.
	if len(nilaiPerAspek) == 0 {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid: tidak ada aspek penilaian yang dikenali.", nil)
		return
	}

	// Cek apakah ini cabang Senam (individual mode):
	// total = jumlah langsung semua input, tanpa pembobotan
	isSenam := false
	var cabangLomba models.CabangLomba
	if err := h.DB.Collection("cabang_lomba").FindOne(ctx, bson.M{"_id": peserta.CabangLombaID}).Decode(&cabangLomba); err == nil {
		if strings.Contains(strings.ToLower(cabangLomba.NamaCabang), "senam") {
			isSenam = true
		}
	}
	if isSenam && !allZeroBobot && len(nilaiPerAspek) > 0 {
		totalNilai = 0
		for _, na := range nilaiPerAspek {
			totalNilai += na.NilaiNum
		}
	}

	// Untuk cabang dengan SEMUA aspek bobot 0% (misal: Bulu Tangkis)
	// Hitung skor kemenangan: bandingkan pasangan "Game X Peserta" vs "Game X Lawan"
	if allZeroBobot {
		// Bangun map nama_aspek -> nilaiNum
		aspekNilaiMap := map[string]float64{}
		for _, na := range nilaiPerAspek {
			aspekNilaiMap[na.NamaAspek] = na.NilaiNum
		}

		// Cek apakah ini format bulu tangkis (ada aspek "Game 1 Peserta")
		_, isBuluTangkis := aspekNilaiMap["Game 1 Peserta"]
		if isBuluTangkis {
			// Hitung jumlah game yang dimenangkan peserta
			gameWins := 0.0
			for _, gameNum := range []string{"1", "2", "3"} {
				skorPeserta := aspekNilaiMap["Game "+gameNum+" Peserta"]
				skorLawan := aspekNilaiMap["Game "+gameNum+" Lawan"]
				if skorPeserta > 0 && skorPeserta > skorLawan {
					gameWins++
				}
			}
			totalNilai = gameWins
		} else {
			// Fallback: jumlahkan langsung (cabang lain yang bobot 0%)
			for _, na := range nilaiPerAspek {
				if na.Bobot == 0 {
					totalNilai += na.NilaiNum
				}
			}
		}
	}

	// Tambahkan bonus (Senam)
	totalNilai += req.Bonus

	now := time.Now()
	filter := bson.M{"peserta_id": pesertaID, "juri_id": user.ID, "babak": req.Babak}
	update := bson.M{
		"$set": bson.M{
			"cabang_lomba_id":   peserta.CabangLombaID,
			"babak":             req.Babak,
			"nilai_per_aspek":   nilaiPerAspek,
			"total_nilai":       totalNilai,
			"bonus":             req.Bonus,
			"status_khusus":     req.StatusKhusus,
			"catatan_tie_break": req.CatatanTieBreak,
			"catatan":           req.Catatan,
			"dinilai_pada":      now,
			"updated_at":        now,
		},
		"$setOnInsert": bson.M{
			"created_at": now,
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err = h.DB.Collection("penilaian").UpdateOne(ctx, filter, update, opts)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan penilaian.", nil)
		return
	}

	// Integrasi bagan gugur (Bagian C & D): bila kedua peserta dalam
	// pertandingan sudah dinilai, pemenang otomatis ditentukan, pertandingan
	// ditandai "selesai", dan pemenangnya dimajukan ke babak berikutnya.
	if err := h.ProsesPemenangDariPenilaian(ctx, pesertaID, req.Babak, user.ID); err != nil {
		// Kegagalan advance tidak menggagalkan simpan nilai — dicatat saja.
		c.Error(err)
	}

	response.Success(c, http.StatusOK, gin.H{
		"pesan":       "Nilai berhasil disimpan.",
		"total_nilai": totalNilai,
	})
}

// PenilaianIndex — GET /juri/penilaian?cabang_lomba_id=xxx&babak=xxx
// Daftar peserta valid dengan penilaian dan status juara.
func (h *Handler) PenilaianIndex(c *gin.Context) {
	cabangIDHex := c.Query("cabang_lomba_id")
	babak := c.Query("babak")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	match := bson.M{}
	if cabangIDHex != "" {
		if oid, err := primitive.ObjectIDFromHex(cabangIDHex); err == nil {
			match["cabang_lomba_id"] = oid
		}
	}

	penilaianMatch := bson.M{"$expr": bson.M{"$eq": []string{"$peserta_id", "$$peserta_id"}}}
	if babak != "" {
		penilaianMatch["babak"] = babak
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$lookup", Value: bson.M{
			"from": "sekolah", "localField": "sekolah_id",
			"foreignField": "_id", "as": "sekolah",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$sekolah", "preserveNullAndEmptyArrays": true}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "cabang_lomba", "localField": "cabang_lomba_id",
			"foreignField": "_id", "as": "cabang_lomba",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$cabang_lomba", "preserveNullAndEmptyArrays": true}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "penilaian",
			"let":  bson.M{"peserta_id": "$_id"},
			"pipeline": mongo.Pipeline{
				{{Key: "$match", Value: penilaianMatch}},
			},
			"as": "penilaian_arr",
		}}},
		{{Key: "$addFields", Value: bson.M{"penilaian": bson.M{"$arrayElemAt": []any{"$penilaian_arr", 0}}}}},
		// Sertakan seluruh riwayat nilai agar bisa digambar di bracket
		{{Key: "$lookup", Value: bson.M{
			"from": "penilaian", "localField": "_id",
			"foreignField": "peserta_id", "as": "riwayat_penilaian",
		}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "juara", "localField": "cabang_lomba_id",
			"foreignField": "cabang_lomba_id", "as": "juara_cabang",
		}}},
		{{Key: "$addFields", Value: bson.M{"juara_cabang_info": bson.M{"$arrayElemAt": []any{"$juara_cabang", 0}}}}},
		{{Key: "$sort", Value: bson.D{{Key: "penilaian.total_nilai", Value: -1}, {Key: "nama_lengkap", Value: 1}}}},
	}

	cursor, err := h.DB.Collection("peserta").Aggregate(ctx, pipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data peserta.", nil)
		return
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err = cursor.All(ctx, &results); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memproses data.", nil)
		return
	}

	if results == nil {
		results = []bson.M{}
	}

	response.Success(c, http.StatusOK, gin.H{"data": results})
}

// PerhitunganRanking — GET /admin/perhitungan/:cabang_lomba
// Menghitung dan mengembalikan ranking peserta untuk cabang lomba tertentu.
func (h *Handler) PerhitunganRanking(c *gin.Context) {
	cabangIDHex := c.Param("cabang_lomba")
	cabangID, err := primitive.ObjectIDFromHex(cabangIDHex)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "cabang_lomba_id tidak valid.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// Ambil info cabang
	var cabang models.CabangLomba
	if err := h.DB.Collection("cabang_lomba").FindOne(ctx, bson.M{"_id": cabangID}).Decode(&cabang); err != nil {
		response.Error(c, http.StatusNotFound, "Cabang lomba tidak ditemukan.", nil)
		return
	}

	// Pipeline: peserta valid + penilaian + sekolah
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"status_verifikasi": bson.M{"$in": []string{"valid", "menunggu", "kurang_syarat", "perlu_verifikasi"}}, "cabang_lomba_id": cabangID}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "sekolah", "localField": "sekolah_id",
			"foreignField": "_id", "as": "sekolah",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$sekolah", "preserveNullAndEmptyArrays": true}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "penilaian",
			"let":  bson.M{"peserta_id": "$_id"},
			"pipeline": mongo.Pipeline{
				{{Key: "$match", Value: bson.M{"$expr": bson.M{"$eq": []string{"$peserta_id", "$$peserta_id"}}}}},
				{{Key: "$sort", Value: bson.D{{Key: "dinilai_pada", Value: -1}}}},
			},
			"as": "penilaian_arr",
		}}},
		{{Key: "$addFields", Value: bson.M{"penilaian": bson.M{"$arrayElemAt": []any{"$penilaian_arr", 0}}}}},
	}

	// Global sort rule: push any status_khusus to the bottom
	pipeline = append(pipeline,
		bson.D{{Key: "$addFields", Value: bson.M{
			"has_status_khusus": bson.M{"$in": []interface{}{
				bson.M{"$ifNull": []interface{}{"$penilaian.status_khusus", ""}},
				[]string{"DNS", "DNF", "DQ", "WO", "RET", "Kiken", "Hansoku", "Shikkaku"},
			}},
			"has_no_score": bson.M{"$eq": []interface{}{
				bson.M{"$type": "$penilaian"},
				"missing",
			}},
		}}},
	)

	// Sorting berdasarkan jenis cabang
	namaCabang := cabang.NamaCabang
	switch namaCabang {
	case "Atletik", "Renang":
		// Waktu tercepat (ascending)
		pipeline = append(pipeline,
			bson.D{{Key: "$sort", Value: bson.D{
				{Key: "has_no_score", Value: 1},
				{Key: "has_status_khusus", Value: 1},
				{Key: "penilaian.total_nilai", Value: 1}, // ascending for time
				{Key: "nama_lengkap", Value: 1},
			}}},
		)
	case "Panjat Tebing":
		// Deteksi apakah ada aspek waktu (Speed → ascending) atau hanya
		// angka (Lead → descending). Deteksi via tipe_input, bukan urutan,
		// karena urutan 1 bisa ditempati aspek lain (mis. "Lawan").
		var aspekWaktu models.AspekPenilaian
		errAspek := h.DB.Collection("aspek_penilaian").FindOne(ctx, bson.M{
			"cabang_lomba_id": cabangID, "tipe_input": "waktu",
		}).Decode(&aspekWaktu)

		if errAspek == nil {
			pipeline = append(pipeline,
				bson.D{{Key: "$sort", Value: bson.D{
					{Key: "has_no_score", Value: 1},
					{Key: "has_status_khusus", Value: 1},
					{Key: "penilaian.total_nilai", Value: 1},
					{Key: "nama_lengkap", Value: 1},
				}}},
			)
		} else {
			pipeline = append(pipeline,
				bson.D{{Key: "$sort", Value: bson.D{
					{Key: "has_no_score", Value: 1},
					{Key: "has_status_khusus", Value: 1},
					{Key: "penilaian.total_nilai", Value: -1},
					{Key: "nama_lengkap", Value: 1},
				}}},
			)
		}
	default:
		// Pencak Silat, Karate, O2SN (descending score)
		pipeline = append(pipeline,
			bson.D{{Key: "$sort", Value: bson.D{
				{Key: "has_no_score", Value: 1},
				{Key: "has_status_khusus", Value: 1},
				{Key: "penilaian.total_nilai", Value: -1},
				{Key: "nama_lengkap", Value: 1},
			}}},
		)
	}

	cursor, err := h.DB.Collection("peserta").Aggregate(ctx, pipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghitung ranking.", nil)
		return
	}
	defer cursor.Close(ctx)

	var results []bson.M
	cursor.All(ctx, &results)
	if results == nil {
		results = []bson.M{}
	}

	// Tambahkan peringkat
	for i := range results {
		results[i]["peringkat"] = i + 1

		// Pencak Silat: cek WMP (selisih >= 3 poin)
		if namaCabang == "Pencak Silat" && i > 0 {
			prevNilai := getNilaiFromResult(results[i-1])
			currNilai := getNilaiFromResult(results[i])
			if prevNilai-currNilai >= 3 {
				results[i]["notifikasi_wmp"] = true
				results[i]["pesan_wmp"] = "Selisih poin >= 3 (WMP). Pertandingan dihentikan sesuai juknis."
			}
		}
	}

	// Ambil data juara yang sudah ditetapkan
	var juaraInfo models.Juara
	juaraErr := h.DB.Collection("juara").FindOne(ctx, bson.M{"cabang_lomba_id": cabangID}).Decode(&juaraInfo)

	resp := gin.H{
		"cabang_lomba": cabang,
		"ranking":      results,
		"total":        len(results),
	}
	if juaraErr == nil {
		resp["juara"] = juaraInfo
	}

	response.Success(c, http.StatusOK, resp)
}

// TetapkanJuara — POST /admin/juara
// Admin menetapkan juara 1/2/3 untuk satu cabang lomba.
func (h *Handler) TetapkanJuara(c *gin.Context) {
	user := middleware.CurrentUser(c)

	var req struct {
		CabangLombaID string  `json:"cabang_lomba_id" binding:"required"`
		Juara1        *string `json:"juara_1"`
		Juara2        *string `json:"juara_2"`
		Juara3        *string `json:"juara_3"`
		Harapan1      *string `json:"harapan_1"`
		Harapan2      *string `json:"harapan_2"`
		Harapan3      *string `json:"harapan_3"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	cabangID, err := primitive.ObjectIDFromHex(req.CabangLombaID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "cabang_lomba_id tidak valid.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	now := time.Now()
	doc := bson.M{
		"cabang_lomba_id": cabangID,
		"ditetapkan_oleh": user.ID,
		"ditetapkan_pada": now,
	}

	// Set field juara/harapan: nil = tidak diubah, "" = dikosongkan,
	// hex valid = ditetapkan. Memungkinkan penetapan otomatis dari bagan.
	setFieldJuara := func(key string, v *string) {
		if v == nil {
			return
		}
		if *v == "" {
			doc[key] = primitive.NilObjectID
			return
		}
		if oid, err := primitive.ObjectIDFromHex(*v); err == nil {
			doc[key] = oid
		}
	}
	setFieldJuara("juara_1", req.Juara1)
	setFieldJuara("juara_2", req.Juara2)
	setFieldJuara("juara_3", req.Juara3)
	setFieldJuara("harapan_1", req.Harapan1)
	setFieldJuara("harapan_2", req.Harapan2)
	setFieldJuara("harapan_3", req.Harapan3)

	filter := bson.M{"cabang_lomba_id": cabangID}
	update := bson.M{"$set": doc, "$setOnInsert": bson.M{"created_at": now}}
	opts := options.Update().SetUpsert(true)

	_, err = h.DB.Collection("juara").UpdateOne(ctx, filter, update, opts)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menetapkan juara.", nil)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"pesan": "Juara berhasil ditetapkan."})
}

// HapusJuara — DELETE /admin/penilaian/:peserta/juara (frontend mengirim cabang_lomba_id di parameter ini)
func (h *Handler) HapusJuara(c *gin.Context) {
	cabangIDHex := c.Param("peserta") // Param di main.go adalah :peserta
	cabangID, err := primitive.ObjectIDFromHex(cabangIDHex)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID tidak valid.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	_, err = h.DB.Collection("juara").DeleteOne(ctx, bson.M{"cabang_lomba_id": cabangID})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus juara.", nil)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"pesan": "Status juara dibatalkan."})
}

// ── Helpers ──

func parseWaktuKeDetik(waktu string) float64 {
	// Format yang dikenali (kolom paling kanan = detik, kiri = menit/jam):
	//   "45.67"        -> 45.67 detik
	//   "01:23.45"     -> 83.45 detik
	//   "00:01:18.40"  -> 78.40 detik
	ruas := strings.Split(strings.TrimSpace(waktu), ":")
	total := 0.0
	for i, part := range ruas {
		pangkat := float64(len(ruas) - 1 - i)
		total += parseAngkaDesimal(part) * math.Pow(60, pangkat)
	}
	return total
}

func parseAngkaDesimal(s string) float64 {
	// Baca digit & titik desimal saja; abaikan karakter lain.
	var v, frac float64
	inFrac := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			if inFrac {
				v += float64(c-'0') * frac
				frac *= 0.1
			} else {
				v = v*10 + float64(c-'0')
			}
		} else if c == '.' && !inFrac {
			inFrac = true
			frac = 0.1
		}
	}
	return v
}

func parseMinSec(s string, menit, detik *float64) (int, error) {
	// Coba parse mm:ss.ms
	var m, d float64
	for i, ch := range s {
		if ch == ':' {
			// Parse menit
			fmt_sscanf(s[:i], &m)
			fmt_sscanf(s[i+1:], &d)
			*menit = m
			*detik = d
			return 2, nil
		}
	}
	// Hanya detik
	fmt_sscanf(s, &d)
	*detik = d
	return 1, nil
}

func fmt_sscanf(s string, v *float64) {
	var val float64
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch >= '0' && ch <= '9' {
			val = val*10 + float64(ch-'0')
		} else if ch == '.' {
			frac := 0.1
			for j := i + 1; j < len(s); j++ {
				if s[j] >= '0' && s[j] <= '9' {
					val += float64(s[j]-'0') * frac
					frac *= 0.1
				}
			}
			break
		}
	}
	*v = val
}

func getNilaiFromResult(r bson.M) float64 {
	pen, ok := r["penilaian"].(bson.M)
	if !ok {
		return 0
	}
	switch v := pen["total_nilai"].(type) {
	case float64:
		return v
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	}
	return 0
}
