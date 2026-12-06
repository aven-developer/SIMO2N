package handlers

import (
	"context"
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
)

// AmbilPengaturan membaca satu dokumen pengaturan_sistem. Jika belum ada,
// dokumen default dibuat secara otomatis (lazy-init).
func (h *Handler) AmbilPengaturan(ctx context.Context) models.PengaturanSistem {
	var p models.PengaturanSistem
	err := h.DB.Collection("pengaturan_sistem").FindOne(ctx, bson.M{}).Decode(&p)
	if err != nil {
		// Belum ada — buat default (buka_pendaftaran=true, lainnya false).
		p = models.PengaturanSistem{
			ID:                       primitive.NewObjectID(),
			BukaPendaftaranPeserta:   true,
			AksesPenilaianJuri:       false,
			TampilkanPengumumanJuara: false,
			DiubahPada:               time.Now(),
		}
		h.DB.Collection("pengaturan_sistem").InsertOne(ctx, p)
	}
	return p
}

// PengaturanIndex — GET /api/v1/pengaturan — ambil pengaturan sistem.
func (h *Handler) PengaturanIndex(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	p := h.AmbilPengaturan(ctx)
	response.Success(c, http.StatusOK, gin.H{"data": p})
}

// PengaturanUpdate — PUT /api/v1/pengaturan — ubah pengaturan (admin only).
func (h *Handler) PengaturanUpdate(c *gin.Context) {
	var req struct {
		BukaPendaftaranPeserta   *bool `json:"buka_pendaftaran_peserta"`
		AksesPenilaianJuri       *bool `json:"akses_penilaian_juri"`
		TampilkanPengumumanJuara *bool `json:"tampilkan_pengumuman_juara"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusUnprocessableEntity, "Data tidak valid.", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// Pastikan dokumen ada (lazy-init)
	current := h.AmbilPengaturan(ctx)

	set := bson.M{"diubah_pada": time.Now()}
	user := middleware.CurrentUser(c)
	set["diubah_oleh"] = user.ID

	if req.BukaPendaftaranPeserta != nil {
		set["buka_pendaftaran_peserta"] = *req.BukaPendaftaranPeserta
	}
	if req.AksesPenilaianJuri != nil {
		set["akses_penilaian_juri"] = *req.AksesPenilaianJuri
	}
	if req.TampilkanPengumumanJuara != nil {
		set["tampilkan_pengumuman_juara"] = *req.TampilkanPengumumanJuara
	}

	_, err := h.DB.Collection("pengaturan_sistem").UpdateOne(
		ctx,
		bson.M{"_id": current.ID},
		bson.M{"$set": set},
		options.Update().SetUpsert(true),
	)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan pengaturan.", nil)
		return
	}

	// Kembalikan pengaturan terbaru
	updated := h.AmbilPengaturan(ctx)
	response.Success(c, http.StatusOK, gin.H{
		"pesan": "Pengaturan tersimpan.",
		"data":  updated,
	})
}

// JuaraPublikIndex — GET /api/v1/juara-publik — daftar juara untuk portal publik.
// Hanya mengembalikan data jika toggle tampilkan_pengumuman_juara aktif.
func (h *Handler) JuaraPublikIndex(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	peng := h.AmbilPengaturan(ctx)
	if !peng.TampilkanPengumumanJuara {
		response.Success(c, http.StatusOK, gin.H{"data": []bson.M{}, "publik": false})
		return
	}

	// Lookup juara + peserta + cabang lomba
	pipeline := mongo.Pipeline{
		{{Key: "$lookup", Value: bson.M{
			"from": "cabang_lomba", "localField": "cabang_lomba_id",
			"foreignField": "_id", "as": "cabang_lomba",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$cabang_lomba", "preserveNullAndEmptyArrays": true}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "peserta", "localField": "juara_1",
			"foreignField": "_id", "as": "juara1_data",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$juara1_data", "preserveNullAndEmptyArrays": true}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "peserta", "localField": "juara_2",
			"foreignField": "_id", "as": "juara2_data",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$juara2_data", "preserveNullAndEmptyArrays": true}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "peserta", "localField": "juara_3",
			"foreignField": "_id", "as": "juara3_data",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$juara3_data", "preserveNullAndEmptyArrays": true}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "peserta", "localField": "harapan_1",
			"foreignField": "_id", "as": "harapan1_data",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$harapan1_data", "preserveNullAndEmptyArrays": true}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "peserta", "localField": "harapan_2",
			"foreignField": "_id", "as": "harapan2_data",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$harapan2_data", "preserveNullAndEmptyArrays": true}}},
		{{Key: "$lookup", Value: bson.M{
			"from": "peserta", "localField": "harapan_3",
			"foreignField": "_id", "as": "harapan3_data",
		}}},
		{{Key: "$unwind", Value: bson.M{"path": "$harapan3_data", "preserveNullAndEmptyArrays": true}}},
		{{Key: "$sort", Value: bson.D{{Key: "cabang_lomba.nama_cabang", Value: 1}}}},
	}

	cursor, err := h.DB.Collection("juara").Aggregate(ctx, pipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data juara.", nil)
		return
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memproses data juara.", nil)
		return
	}
	if results == nil {
		results = []bson.M{}
	}

	// Sanitize: hanya kirim nama_lengkap dari peserta, bukan data lengkap
	for i := range results {
		sanitizePeserta := func(key string) {
			if p, ok := results[i][key].(bson.M); ok && p != nil {
				results[i][key] = gin.H{
					"nama_lengkap": p["nama_lengkap"],
					"asal_sekolah": nil,
				}
				if sid, ok := p["sekolah_id"].(primitive.ObjectID); ok {
					var sek models.Sekolah
					if err := h.DB.Collection("sekolah").FindOne(ctx, bson.M{"_id": sid}).Decode(&sek); err == nil {
						results[i][key].(gin.H)["asal_sekolah"] = sek.NamaSekolah
					}
				}
			} else {
				results[i][key] = nil
			}
		}
		sanitizePeserta("juara1_data")
		sanitizePeserta("juara2_data")
		sanitizePeserta("juara3_data")
		sanitizePeserta("harapan1_data")
		sanitizePeserta("harapan2_data")
		sanitizePeserta("harapan3_data")
	}

	response.Success(c, http.StatusOK, gin.H{"data": results, "publik": true})
}
