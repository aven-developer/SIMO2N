package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"o2sn-backend/internal/response"
)

// hexOrNil mengembalikan hex string dari *primitive.ObjectID, atau nil kalau
// pointer-nya kosong — dipakai supaya field opsional (mis. sekolah_id user
// admin_provinsi) tidak jadi string kosong yang membingungkan di JSON.
func hexOrNil(id *primitive.ObjectID) any {
	if id == nil {
		return nil
	}
	return id.Hex()
}

// parseObjectIDParam mengambil URL param (mis. "peserta") lalu men-decode-nya
// sebagai ObjectID, padanan Route Model Binding {peserta} di Laravel.
func parseObjectIDParam(c *gin.Context, name string) (primitive.ObjectID, bool) {
	raw := c.Param(name)
	id, err := primitive.ObjectIDFromHex(raw)
	if err != nil {
		return primitive.ObjectID{}, false
	}
	return id, true
}

// parsePageParams membaca query "page" (default 1) dan "per_page"/default,
// padanan paginate($perPage) di Eloquent.
func parsePageParams(c *gin.Context, defaultPerPage int) (page int, perPage int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ = strconv.Atoi(c.DefaultQuery("per_page", strconv.Itoa(defaultPerPage)))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = defaultPerPage
	}
	return
}

// parseTanggal membaca tanggal berformat "YYYY-MM-DD" dari input form/JSON,
// padanan validasi 'date' Laravel + cast tanggal_lahir.
func parseTanggal(s string) (time.Time, bool) {
	for _, layout := range []string{
		"2006-01-02",
		"2006/01/02",
		"20060102",
		"02-01-2006",
		"02/01/2006",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// CabangLombaIndex — GET /api/v1/cabang-lomba
func (h *Handler) CabangLombaIndex(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	cursor, err := h.DB.Collection("cabang_lomba").Find(ctx, bson.M{"status_aktif": true})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat cabang lomba.", nil)
		return
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err := cursor.All(ctx, &results); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memuat cabang lomba.", nil)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"data": results})
}
