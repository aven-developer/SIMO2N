package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"o2sn-backend/internal/middleware"
	"o2sn-backend/internal/response"
)

type cabangLombaHitung struct {
	CabangLombaID    string `json:"cabang_lomba_id"`
	NamaCabang       string `json:"nama_cabang"`
	StatusVerifikasi string `json:"status_verifikasi"`
	Jumlah           int    `json:"jumlah"`
}

// Statistik — GET /api/v1/dashboard/statistik — padanan DashboardController::statistik().
func (h *Handler) DashboardStatistik(c *gin.Context) {
	user := middleware.CurrentUser(c)
	coll := h.DB.Collection("peserta")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	filter := bson.M{}
	var filterSekolahID *primitive.ObjectID
	if user.Role == "sekolah" && user.SekolahID != nil {
		filterSekolahID = user.SekolahID
		filter["sekolah_id"] = *user.SekolahID
	}

	total, _ := coll.CountDocuments(ctx, filter)
	valid, _ := coll.CountDocuments(ctx, mergeFilter(filter, "status_verifikasi", "valid"))
	tidakValid, _ := coll.CountDocuments(ctx, mergeFilter(filter, "status_verifikasi", "tidak_valid"))
	kurangSyarat, _ := coll.CountDocuments(ctx, mergeFilter(filter, "status_verifikasi", "kurang_syarat"))
	belumValid, _ := coll.CountDocuments(ctx, mergeFilter(filter, "status_verifikasi", "belum_valid"))
	perluReview, _ := coll.CountDocuments(ctx, mergeFilter(filter, "status_verifikasi", "perlu_review"))
	menunggu, _ := coll.CountDocuments(ctx, mergeFilter(filter, "status_verifikasi", "menunggu"))

	perCabang, err := h.hitungPerCabangLomba(ctx, filterSekolahID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghitung rekap per cabang lomba.", nil)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"data": gin.H{
		"total_peserta":    total,
		"valid":            valid,
		"tidak_valid":      tidakValid,
		"kurang_syarat":    kurangSyarat,
		"belum_valid":      belumValid,
		"perlu_review":     perluReview,
		"menunggu":         menunggu,
		"per_cabang_lomba": perCabang,
	}})
}

func mergeFilter(base bson.M, key string, val any) bson.M {
	out := bson.M{key: val}
	for k, v := range base {
		out[k] = v
	}
	return out
}

// hitungPerCabangLomba — padanan DashboardController::hitungPerCabangLomba(),
// dihitung lewat aggregation pipeline MongoDB native persis seperti versi
// Laravel (grouping di level database), lalu nama cabang lombanya
// dilengkapi lewat lookup terpisah ke collection cabang_lomba.
func (h *Handler) hitungPerCabangLomba(ctx context.Context, sekolahID *primitive.ObjectID) ([]cabangLombaHitung, error) {
	pipeline := bson.A{}
	if sekolahID != nil {
		pipeline = append(pipeline, bson.M{"$match": bson.M{"sekolah_id": *sekolahID}})
	}
	pipeline = append(pipeline, bson.M{
		"$group": bson.M{
			"_id": bson.M{
				"cabang_lomba_id":    "$cabang_lomba_id",
				"status_verifikasi": "$status_verifikasi",
			},
			"jumlah": bson.M{"$sum": 1},
		},
	})

	cursor, err := h.DB.Collection("peserta").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var raw []struct {
		ID struct {
			CabangLombaID    primitive.ObjectID `bson:"cabang_lomba_id"`
			StatusVerifikasi string             `bson:"status_verifikasi"`
		} `bson:"_id"`
		Jumlah int `bson:"jumlah"`
	}
	if err := cursor.All(ctx, &raw); err != nil {
		return nil, err
	}

	// Kumpulkan cabang_lomba_id unik lalu ambil namanya sekaligus (mirip
	// CabangLomba::whereIn('_id', $cabangIds)->pluck(...) di Laravel).
	idSet := map[primitive.ObjectID]bool{}
	for _, r := range raw {
		idSet[r.ID.CabangLombaID] = true
	}
	ids := make([]primitive.ObjectID, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}

	namaCabang := map[primitive.ObjectID]string{}
	if len(ids) > 0 {
		cCursor, err := h.DB.Collection("cabang_lomba").Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
		if err == nil {
			var cabangs []struct {
				ID         primitive.ObjectID `bson:"_id"`
				NamaCabang string             `bson:"nama_cabang"`
			}
			_ = cCursor.All(ctx, &cabangs)
			for _, cb := range cabangs {
				namaCabang[cb.ID] = cb.NamaCabang
			}
		}
	}

	result := make([]cabangLombaHitung, 0, len(raw))
	for _, r := range raw {
		result = append(result, cabangLombaHitung{
			CabangLombaID:    r.ID.CabangLombaID.Hex(),
			NamaCabang:       namaCabang[r.ID.CabangLombaID],
			StatusVerifikasi: r.ID.StatusVerifikasi,
			Jumlah:           r.Jumlah,
		})
	}
	return result, nil
}
