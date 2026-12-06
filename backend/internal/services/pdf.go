package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

// LaporanRow — satu baris laporan peserta, padanan data yang dipakai
// resources/views/laporan/pdf.blade.php dan app/Exports/PesertaExport.php.
type LaporanRow struct {
	NamaLengkap      string
	Nisn             string
	NamaSekolah      string
	KabupatenKota    string
	NamaCabang       string
	NamaPelatih      string
	NoHpPelatih      string
	StatusVerifikasi string
	Catatan          string
}

var statusBadgeColor = map[string][3]int{
	"valid":        {46, 204, 113},
	"tidak_valid":  {231, 76, 60},
	"belum_valid":  {243, 156, 18},
	"perlu_review": {156, 163, 175},
	"menunggu":     {156, 163, 175},
}

func formatStatus(status string) string {
	return strings.ToUpper(strings.ReplaceAll(status, "_", " "))
}

func GeneratePesertaPDF(rows []LaporanRow, statusFilter string) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.AddPage()

	// Header Keren Moderen
	pdf.SetFillColor(26, 60, 123)
	pdf.Rect(0, 0, 297, 25, "F")
	pdf.SetFont("Helvetica", "B", 18)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetXY(15, 8)
	pdf.CellFormat(0, 10, "SISTEM INFORMASI O2SN PROVINSI", "", 1, "L", false, 0, "")
	
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetXY(15, 8)
	pdf.CellFormat(267, 10, "Dicetak: "+time.Now().Format("02 Jan 2006, 15:04 WIB"), "", 1, "R", false, 0, "")

	pdf.SetXY(15, 30)
	pdf.SetFont("Helvetica", "B", 14)
	pdf.SetTextColor(40, 40, 40)
	pdf.CellFormat(0, 8, "Laporan Data Peserta", "", 1, "L", false, 0, "")
	
	if statusFilter != "" {
		pdf.SetFont("Helvetica", "", 10)
		pdf.SetTextColor(100, 100, 100)
		pdf.CellFormat(0, 6, "Filter Status: "+strings.ToUpper(strings.ReplaceAll(statusFilter, "_", " ")), "", 1, "L", false, 0, "")
	}
	pdf.Ln(5)

	headers := []string{"No", "Nama Peserta", "NISN", "Sekolah", "Cabang Lomba", "Nama Pelatih", "Status"}
	widths := []float64{10, 50, 25, 60, 40, 45, 35}

	// Table Header
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetFillColor(241, 245, 249) // Slate 100
	pdf.SetTextColor(51, 65, 85) // Slate 700
	pdf.SetDrawColor(203, 213, 225) // Slate 300
	pdf.SetLineWidth(0.3)

	for i, h := range headers {
		pdf.CellFormat(widths[i], 10, h, "B", 0, "L", true, 0, "")
	}
	pdf.Ln(-1)

	// Table Body
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(15, 23, 42) // Slate 900

	if len(rows) == 0 {
		pdf.CellFormat(265, 12, "Tidak ada data peserta.", "B", 1, "C", false, 0, "")
	}

	for i, r := range rows {
		pdf.CellFormat(widths[0], 9, fmt.Sprintf("%d", i+1), "B", 0, "L", false, 0, "")
		pdf.CellFormat(widths[1], 9, r.NamaLengkap, "B", 0, "L", false, 0, "")
		pdf.CellFormat(widths[2], 9, r.Nisn, "B", 0, "L", false, 0, "")
		
		sekolah := r.NamaSekolah
		if sekolah == "" { sekolah = "-" }
		pdf.CellFormat(widths[3], 9, sekolah, "B", 0, "L", false, 0, "")
		
		cabang := r.NamaCabang
		if cabang == "" { cabang = "-" }
		pdf.CellFormat(widths[4], 9, cabang, "B", 0, "L", false, 0, "")
		
		pelatih := r.NamaPelatih
		if pelatih == "" { pelatih = "-" }
		pdf.CellFormat(widths[5], 9, pelatih, "B", 0, "L", false, 0, "")

		status := strings.ToUpper(strings.ReplaceAll(r.StatusVerifikasi, "_", " "))
		pdf.CellFormat(widths[6], 9, status, "B", 0, "L", false, 0, "")
		pdf.Ln(-1)
	}

	var buf strings.Builder
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return []byte(buf.String()), nil
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
