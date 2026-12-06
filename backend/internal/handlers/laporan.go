package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"o2sn-backend/internal/response"
	"o2sn-backend/internal/services"
)

// buildLaporanRows menjalankan pipeline lookup yang sama dengan PesertaIndex
// lalu memetakannya ke services.LaporanRow, dipakai bareng oleh export PDF
// dan Excel — padanan query di LaporanController::pdf()/excel() versi Laravel.
func (h *Handler) buildLaporanRows(ctx context.Context, statusFilter string) ([]services.LaporanRow, error) {
	match := bson.M{}
	if statusFilter != "" {
		match["status_verifikasi"] = statusFilter
	}

	pipeline := pesertaLookupPipeline(match, bson.D{{Key: "nama_lengkap", Value: 1}}, 0, 0)
	cursor, err := h.DB.Collection("peserta").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var raw []bson.M
	if err := cursor.All(ctx, &raw); err != nil {
		return nil, err
	}

	rows := make([]services.LaporanRow, 0, len(raw))
	for _, r := range raw {
		rows = append(rows, services.LaporanRow{
			NamaLengkap:      strOr(r["nama_lengkap"]),
			Nisn:             strOr(r["nisn"]),
			NamaSekolah:      nestedStr(r, "sekolah", "nama_sekolah"),
			KabupatenKota:    nestedStr(r, "sekolah", "kabupaten_kota"),
			NamaCabang:       nestedStr(r, "cabang_lomba", "nama_cabang"),
			NamaPelatih:      nestedStr(r, "pelatih", "nama_lengkap"),
			NoHpPelatih:      nestedStr(r, "pelatih", "no_hp"),
			StatusVerifikasi: strOr(r["status_verifikasi"]),
			Catatan:          strOr(r["verification_notes"]),
		})
	}
	return rows, nil
}

func strOr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func nestedStr(r bson.M, parent, field string) string {
	if p, ok := r[parent].(bson.M); ok {
		return strOr(p[field])
	}
	if p, ok := r[parent].(primitive.M); ok {
		return strOr(p[field])
	}
	return ""
}

// Pdf — GET /api/v1/admin/laporan/pdf?status_verifikasi=... — padanan LaporanController::pdf().
func (h *Handler) LaporanPdf(c *gin.Context) {
	statusFilter := c.Query("status_verifikasi")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()

	rows, err := h.buildLaporanRows(ctx, statusFilter)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyiapkan laporan.", nil)
		return
	}

	pdfBytes, err := services.GeneratePesertaPDF(rows, statusFilter)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat file PDF.", nil)
		return
	}

	fileName := fmt.Sprintf("laporan-peserta-o2sn-%s.pdf", time.Now().Format("20060102-150405"))
	c.Header("Content-Disposition", "attachment; filename=\""+fileName+"\"")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

// Excel — GET /api/v1/admin/laporan/excel?status_verifikasi=... — padanan LaporanController::excel().
func (h *Handler) LaporanExcel(c *gin.Context) {
	statusFilter := c.Query("status_verifikasi")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()

	rows, err := h.buildLaporanRows(ctx, statusFilter)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menyiapkan laporan.", nil)
		return
	}

	xlsxBytes, err := services.GeneratePesertaExcel(rows)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat file Excel.", nil)
		return
	}

	fileName := fmt.Sprintf("laporan-peserta-o2sn-%s.xlsx", time.Now().Format("20060102-150405"))
	c.Header("Content-Disposition", "attachment; filename=\""+fileName+"\"")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", xlsxBytes)
}
