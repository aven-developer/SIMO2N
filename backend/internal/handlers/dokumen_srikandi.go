package handlers

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-pdf/fpdf"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"

	"o2sn-backend/internal/models"
)

// CetakBAVerifikasi — GET /admin/penilaian/cetak/ba-verifikasi?cabang_lomba_id=xxx
// Berita Acara Pemenang O2SN per cabang olahraga. Template mengikuti format
// berita acara resmi (Dewan Juri + hasil juara) dan isinya menyesuaikan
// cabang olahraga yang dipilih.
func (h *Handler) CetakBAVerifikasi(c *gin.Context) {
	cabangID, cabang, err := h.parseCabangParam(c)
	if err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// ── Ambil penetapan juara cabang ini ──
	var juaraDoc models.Juara
	_ = h.DB.Collection("juara").FindOne(ctx, bson.M{"cabang_lomba_id": cabangID}).Decode(&juaraDoc)

	slots := []struct {
		label string
		id    primitive.ObjectID
	}{
		{"JUARA I", juaraDoc.Juara1},
		{"JUARA II", juaraDoc.Juara2},
		{"JUARA III", juaraDoc.Juara3},
		{"HARAPAN I", juaraDoc.Harapan1},
		{"HARAPAN II", juaraDoc.Harapan2},
		{"HARAPAN III", juaraDoc.Harapan3},
	}

	ids := make([]primitive.ObjectID, 0, len(slots))
	for _, s := range slots {
		if !s.id.IsZero() {
			ids = append(ids, s.id)
		}
	}

	pesertaMap := map[primitive.ObjectID]models.Peserta{}
	if len(ids) > 0 {
		cur, err := h.DB.Collection("peserta").Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
		if err == nil {
			var ps []models.Peserta
			if cur.All(ctx, &ps) == nil {
				for _, p := range ps {
					pesertaMap[p.ID] = p
				}
			}
			cur.Close(ctx)
		}
	}

	// Sekolah per peserta (untuk kolom Instansi & Kab/Kota)
	sekolahMap := map[primitive.ObjectID]models.Sekolah{}
	for _, p := range pesertaMap {
		if _, ok := sekolahMap[p.SekolahID]; !ok && !p.SekolahID.IsZero() {
			var s models.Sekolah
			if err := h.DB.Collection("sekolah").FindOne(ctx, bson.M{"_id": p.SekolahID}).Decode(&s); err == nil {
				sekolahMap[p.SekolahID] = s
			}
		}
	}

	// ── Bagi juara per jenis kelamin (format BA memakai PUTRA & PUTRI) ──
	type barisBA struct {
		urutan   string
		nama     string
		instansi string
		kabkota  string
	}
	var putra, putri []barisBA
	for _, s := range slots {
		p, ok := pesertaMap[s.id]
		if !ok {
			continue
		}
		row := barisBA{urutan: s.label, nama: p.NamaLengkap}
		if sek, ok := sekolahMap[p.SekolahID]; ok {
			row.instansi = sek.NamaSekolah
			row.kabkota = sek.KabupatenKota
		}
		if p.JenisKelamin == "P" {
			putri = append(putri, row)
		} else {
			putra = append(putra, row)
		}
	}

	// Selalu 6 baris: JUARA I-III PUTRA lalu JUARA I-III PUTRI (diisi "-" bila kosong)
	urutan := [...]string{"JUARA I", "JUARA II", "JUARA III"}
	daftar := make([]barisBA, 0, 6)
	for i := 0; i < 3; i++ {
		r := barisBA{urutan: urutan[i] + " PUTRA"}
		if i < len(putra) {
			r.nama, r.instansi, r.kabkota = putra[i].nama, putra[i].instansi, putra[i].kabkota
		}
		daftar = append(daftar, r)
	}
	for i := 0; i < 3; i++ {
		r := barisBA{urutan: urutan[i] + " PUTRI"}
		if i < len(putri) {
			r.nama, r.instansi, r.kabkota = putri[i].nama, putri[i].instansi, putri[i].kabkota
		}
		daftar = append(daftar, r)
	}

	// ── PDF ──
	now := time.Now()
	tahun := now.Year()

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(20, 20, 20)
	pdf.SetAutoPageBreak(true, 20)
	pdf.AddPage()

	// Kop Surat Resmi
	drawKopSurat(pdf)

	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(0, 4.5, "BERITA ACARA", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 4.5, "OLIMPIADE OLAHRAGA SISWA NASIONAL (O2SN)", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 4.5, "CABANG OLAHRAGA "+strings.ToUpper(cabang.NamaCabang), "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 4.5, "JENJANG SD/MI/SEDERAJAT", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 4.5, fmt.Sprintf("TINGKAT PROVINSI JAWA TIMUR TAHUN %d", tahun), "", 1, "C", false, 0, "")
	pdf.Ln(4)

	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(40, 40, 40)
	pdf.CellFormat(50, 4.5, "Nomor", "", 0, "L", false, 0, "")
	pdf.CellFormat(0, 4.5, fmt.Sprintf(": 400.4/3803/101.1/%d", tahun), "", 1, "L", false, 0, "")
	pdf.CellFormat(50, 4.5, "Cabang Olahraga", "", 0, "L", false, 0, "")
	pdf.CellFormat(0, 4.5, ": "+cabang.NamaCabang, "", 1, "L", false, 0, "")
	pdf.Ln(4)

	pembukaan := fmt.Sprintf(
		"Dengan Rahmat Tuhan Yang Maha Esa, pada hari ini %s tanggal %d bulan %s tahun %d, kami Dewan Juri Olimpiade Olahraga Siswa Nasional (O2SN) Cabang Olahraga %s jenjang SD/MI Tingkat Provinsi Jawa Timur Tahun %d yang terdiri dari:",
		namaHariID(now.Weekday()), now.Day(), namaBulanID(now.Month()), tahun, cabang.NamaCabang, tahun,
	)
	pdf.MultiCell(0, 5, pembukaan, "", "J", false)
	pdf.Ln(2)

	pdf.SetX(35)
	pdf.MultiCell(0, 5, "1. ........................................................................  Selaku Ketua merangkap anggota\n2. ........................................................................  Selaku Anggota\n3. ........................................................................  Selaku Anggota", "", "L", false)
	pdf.Ln(2)

	lampiran := fmt.Sprintf(
		"Setelah melihat dan menyaksikan jalannya Olimpiade Olahraga Siswa Nasional (O2SN) Cabang Olahraga %s secara luring Tingkat Provinsi Jawa Timur Tahun %d pada tanggal %d bulan %s tahun %d pukul 08.00 WIB sampai dengan selesai, bertempat di Surabaya, dengan hasil juara sebagai berikut:",
		cabang.NamaCabang, tahun, now.Day(), namaBulanID(now.Month()), tahun,
	)
	pdf.MultiCell(0, 5, lampiran, "", "J", false)
	pdf.Ln(4)

	// Tabel hasil juara
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetFillColor(241, 245, 249) // Slate 100
	pdf.SetTextColor(51, 65, 85)    // Slate 700
	pdf.SetDrawColor(203, 213, 225) // Slate 300
	pdf.SetLineWidth(0.3)

	pdf.CellFormat(12, 8, "No", "1", 0, "C", true, 0, "")
	pdf.CellFormat(34, 8, "Urutan Juara", "1", 0, "C", true, 0, "")
	pdf.CellFormat(50, 8, "Peserta", "1", 0, "C", true, 0, "")
	pdf.CellFormat(42, 8, "Instansi", "1", 0, "C", true, 0, "")
	pdf.CellFormat(20, 8, "Kab/Kota", "1", 0, "C", true, 0, "")
	pdf.CellFormat(12, 8, "Nilai", "1", 1, "C", true, 0, "")

	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(15, 23, 42) // Slate 900
	for i, r := range daftar {
		nama := r.nama
		if nama == "" {
			nama = "-"
		}
		instansi := r.instansi
		if instansi == "" {
			instansi = "-"
		}
		kabkota := r.kabkota
		if kabkota == "" {
			kabkota = "-"
		}
		pdf.CellFormat(12, 7, fmt.Sprintf("%d", i+1), "1", 0, "C", false, 0, "")
		pdf.CellFormat(34, 7, r.urutan, "1", 0, "C", false, 0, "")
		pdf.CellFormat(50, 7, truncate(nama, 24), "1", 0, "L", false, 0, "")
		pdf.CellFormat(42, 7, truncate(instansi, 24), "1", 0, "L", false, 0, "")
		pdf.CellFormat(20, 7, truncate(kabkota, 12), "1", 0, "C", false, 0, "")
		pdf.CellFormat(12, 7, "-", "1", 1, "C", false, 0, "")
	}

	pdf.Ln(4)
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(40, 40, 40)
	pdf.MultiCell(0, 5, "Demikian Keputusan Dewan Juri ini bersifat mengikat dan dapat dipertanggung jawabkan.", "", "J", false)

	pdf.Ln(6)
	pdf.CellFormat(0, 4.5, fmt.Sprintf("Surabaya, %d %s %d", now.Day(), namaBulanID(now.Month()), tahun), "", 1, "L", false, 0, "")
	pdf.Ln(12)
	pdf.CellFormat(56, 5, "JURI I", "", 0, "C", false, 0, "")
	pdf.CellFormat(57, 5, "JURI II", "", 0, "C", false, 0, "")
	pdf.CellFormat(57, 5, "JURI III", "", 1, "C", false, 0, "")
	pdf.Ln(12)
	pdf.CellFormat(56, 5, "( ............................. )", "", 0, "C", false, 0, "")
	pdf.CellFormat(57, 5, "( ............................. )", "", 0, "C", false, 0, "")
	pdf.CellFormat(57, 5, "( ............................. )", "", 1, "C", false, 0, "")

	filename := fmt.Sprintf("BA-Pemenang-%s-%d.pdf", sanitizeFilename(cabang.NamaCabang), tahun)
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	pdf.Output(c.Writer)
}

// CetakSKPeserta — GET /admin/dokumen/sk-peserta/download?cabang_lomba_id=xxx
// SK Peserta: keputusan penetapan peserta terverifikasi + lampiran daftar peserta.
// Template mengikuti format resmi (kop surat Dinas Pendidikan) seperti SK Juara.
func (h *Handler) CetakSKPeserta(c *gin.Context) {
	cabangID, cabang, err := h.parseCabangParam(c)
	if err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	cursor, err := h.DB.Collection("peserta").Find(ctx,
		bson.M{"cabang_lomba_id": cabangID, "status_verifikasi": "valid"},
		options.Find().SetSort(bson.D{{Key: "nama_lengkap", Value: 1}}),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
		return
	}
	defer cursor.Close(ctx)

	var pesertaList []models.Peserta
	cursor.All(ctx, &pesertaList)

	// Lookup sekolah
	sekolahMap := map[primitive.ObjectID]string{}
	for _, p := range pesertaList {
		if _, ok := sekolahMap[p.SekolahID]; !ok {
			var s models.Sekolah
			if err := h.DB.Collection("sekolah").FindOne(ctx, bson.M{"_id": p.SekolahID}).Decode(&s); err == nil {
				sekolahMap[p.SekolahID] = s.NamaSekolah
			}
		}
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(20, 20, 20)
	pdf.SetAutoPageBreak(true, 20)

	// --- HALAMAN 1 : KEPUTUSAN ---
	pdf.AddPage()

	// Kop Surat Resmi
	drawKopSurat(pdf)

	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(0, 5, "KEPUTUSAN", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "KEPALA DINAS PENDIDIKAN PROVINSI JAWA TIMUR", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "NOMOR : 188.4/3835/101.1/2026", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "TENTANG", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "PENETAPAN PESERTA TERVERIFIKASI OLIMPIADE OLAHRAGA SISWA NASIONAL (O2SN)", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "JENJANG SD/MI/SEDERAJAT", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "TINGKAT PROVINSI JAWA TIMUR TAHUN 2026", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "PADA CABANG OLAHRAGA "+strings.ToUpper(cabang.NamaCabang), "", 1, "C", false, 0, "")
	pdf.Ln(8)

	renderSKRow(pdf, "MENIMBANG", "1.", "Bahwa Pendidikan Nasional tidak hanya berfokus pada penguatan kompetensi akademik, tetapi juga pada pengembangan potensi nonakademik murid secara menyeluruh. Pendidikan olahraga memiliki peran strategis dalam pembentukan karakter, kesehatan jasmani, serta kompetensi sosial murid. Melalui integrasi nilai-nilai positif dalam kegiatan olahraga, pendidikan diharapkan mampu mencetak generasi yang sehat secara fisik, matang secara emosional dan sosial, serta berdaya saing.")
	renderSKRow(pdf, "", "2.", "Bahwa dalam rangka menindaklanjuti hal tersebut, maka Dinas Pendidikan Provinsi Jawa Timur telah menyelenggarakan Olimpiade Olahraga Siswa Nasional (O2SN) jenjang SD/MI/Sederajat Tingkat Provinsi Jawa Timur Tahun 2026, khususnya pada cabang olahraga "+cabang.NamaCabang+".")
	renderSKRow(pdf, "", "3.", "Bahwa berdasarkan hasil verifikasi administrasi peserta, maka perlu ditetapkan daftar peserta terverifikasi pada cabang olahraga "+cabang.NamaCabang+" dengan Keputusan Kepala Dinas Pendidikan Provinsi Jawa Timur.")

	renderSKRow(pdf, "MENGINGAT", "1.", "Undang-Undang No. 20 Tahun 2003 tentang Sistem Pendidikan Nasional.")
	renderSKRow(pdf, "", "2.", "Undang-Undang Nomor 9 Tahun 2015 tentang Perubahan Kedua atas Undang-Undang Nomor 23 Tahun 2014 tentang Pemerintah Daerah.")
	renderSKRow(pdf, "", "3.", "Mengatur kewenangan dan hubungan pusat-daerah dalam penyelenggaraan pendidikan.")
	renderSKRow(pdf, "", "4.", "Undang-Undang Nomor 11 Tahun 2022 tentang Keolahragaan.")
	renderSKRow(pdf, "", "5.", "Peraturan Presiden Republik Indonesia Nomor 86 Tahun 2021 tentang Desain Besar Olahraga Nasional (DBON).")
	renderSKRow(pdf, "", "6.", "Peraturan Presiden Republik Indonesia Nomor 108 Tahun 2024 tentang Desain Besar Manajemen Talenta Nasional (DBMTN).")
	renderSKRow(pdf, "", "7.", "Peraturan Menteri Pendidikan Nasional Nomor 34 Tahun 2006 tentang Pembinaan Prestasi Peserta Didik yang Memiliki Potensi Kecerdasan dan/ Bakat Istimewa.")
	renderSKRow(pdf, "", "8.", "Peraturan Menteri Pendidikan Nasional Nomor 39 Tahun 2008 tentang Pembinaan Kesiswaan.")
	renderSKRow(pdf, "", "9.", "Peraturan Menteri Pendidikan dan Kebudayaan Nomor 87 Tahun 2017 tentang Penguatan Pendidikan Karakter Menjadi dasar penguatan karakter peserta didik termasuk dalam kegiatan olahraga.")
	renderSKRow(pdf, "", "10.", "Peraturan Menteri Pendidikan Dasar dan Menengah Republik Indonesia Nomor 26 Tahun 2025 tentang Standar Pengelolaan pada Pendidikan Anak Usia Dini, Jenjang Pendidikan Dasar, dan Jenjang Pendidikan Menengah.")
	renderSKRow(pdf, "", "11.", "Panduan Teknis Olimpiade Olahraga Siswa Nasional (O2SN) Jenjang Sekolah Dasar (SD) yang diterbitkan oleh Balai Pengembangan Talenta Indonesia Kementerian Pendidikan Dasar dan Menengah Tahun 2026.")
	renderSKRow(pdf, "", "12.", "Berita Acara Hasil Verifikasi Peserta pada masing-masing cabang olahraga yang keabsahannya dipertanggungjawabkan oleh verifikator.")

	pdf.Ln(4)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(0, 6, "MEMUTUSKAN", "", 1, "C", false, 0, "")
	pdf.Ln(4)

	renderSKRow(pdf, "MENETAPKAN", "", "KEPUTUSAN KEPALA DINAS PENDIDIKAN PROVINSI JAWA TIMUR TENTANG PENETAPAN PESERTA TERVERIFIKASI OLIMPIADE OLAHRAGA SISWA NASIONAL (O2SN) JENJANG SD/MI/SEDERAJAT TINGKAT PROVINSI JAWA TIMUR TAHUN 2026 PADA CABANG OLAHRAGA "+strings.ToUpper(cabang.NamaCabang)+".")
	pdf.Ln(4)

	pdf.AddPage() // Halaman diktum
	renderSKRow(pdf, "Pertama", ":", "Nama-nama peserta yang tercantum dalam lampiran Keputusan ini ditetapkan sebagai peserta terverifikasi Olimpiade Olahraga Siswa Nasional (O2SN) jenjang SD/MI/Sederajat Tingkat Provinsi Jawa Timur Tahun 2026 pada cabang olahraga "+cabang.NamaCabang+".")
	renderSKRow(pdf, "Kedua", ":", "Peserta terverifikasi sebagaimana dimaksud pada diktum Pertama berhak mengikuti seluruh rangkaian pertandingan/perlombaan pada cabang olahraga "+cabang.NamaCabang+" dalam Olimpiade Olahraga Siswa Nasional (O2SN) Tingkat Provinsi Jawa Timur Tahun 2026.")
	renderSKRow(pdf, "Ketiga", ":", "Jika di kemudian hari terdapat kekeliruan dalam penetapan keputusan ini, akan diadakan perbaikan seperlunya.")
	renderSKRow(pdf, "Keempat", ":", "Keputusan ini berlaku pada tanggal ditetapkan.")

	ttdKepalaDinasDitetapkan(pdf)

	tembusanSK(pdf)

	// --- HALAMAN LAMPIRAN ---
	pdf.AddPage()
	lampiranHeader(pdf, "188.4/3835/101.1/2026", "3 Juli 2026")

	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(0, 5, "DAFTAR PESERTA TERVERIFIKASI OLIMPIADE OLAHRAGA SISWA NASIONAL", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "JENJANG SD/MI/SEDERAJAT", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "TINGKAT PROVINSI JAWA TIMUR TAHUN 2026", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "CABANG OLAHRAGA : "+strings.ToUpper(cabang.NamaCabang), "", 1, "C", false, 0, "")
	pdf.Ln(10)

	// Tabel
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetLineWidth(0.3)
	// Header Tabel (Width Total: 170 = No(12) + Nama(55) + NISN(25) + JK(12) + Sekolah(66))
	pdf.CellFormat(12, 10, "No", "1", 0, "C", false, 0, "")
	pdf.CellFormat(55, 10, "Nama Peserta", "1", 0, "C", false, 0, "")
	pdf.CellFormat(25, 10, "NISN", "1", 0, "C", false, 0, "")
	pdf.CellFormat(12, 10, "JK", "1", 0, "C", false, 0, "")
	pdf.CellFormat(66, 10, "Asal Sekolah", "1", 1, "C", false, 0, "")

	pdf.SetFont("Helvetica", "", 9)
	for i, p := range pesertaList {
		jk := "L"
		if p.JenisKelamin == "P" {
			jk = "P"
		}
		sekolah := sekolahMap[p.SekolahID]
		if sekolah == "" {
			sekolah = "-"
		}
		pdf.CellFormat(12, 9, fmt.Sprintf("%d", i+1), "1", 0, "C", false, 0, "")
		pdf.CellFormat(55, 9, p.NamaLengkap, "1", 0, "L", false, 0, "")
		pdf.CellFormat(25, 9, p.Nisn, "1", 0, "L", false, 0, "")
		pdf.CellFormat(12, 9, jk, "1", 0, "C", false, 0, "")
		pdf.CellFormat(66, 9, truncate(sekolah, 45), "1", 1, "L", false, 0, "")
	}

	ttdKepalaDinas(pdf)

	filename := fmt.Sprintf("SK-Peserta-%s-%d.pdf", sanitizeFilename(cabang.NamaCabang), time.Now().Year())
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	pdf.Output(c.Writer)
}

// CetakSKJuara — GET /admin/dokumen/sk-juara/download
// Mencetak SK Juara Global untuk seluruh cabang lomba sesuai format resmi Dinas Pendidikan Jatim.
func (h *Handler) CetakSKJuara(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	// Ambil semua cabang lomba
	var cabangList []models.CabangLomba
	cursor, err := h.DB.Collection("cabang_lomba").Find(ctx, bson.M{})
	if err == nil {
		cursor.All(ctx, &cabangList)
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(20, 20, 20)
	pdf.SetAutoPageBreak(true, 20)
	
	// --- HALAMAN 1 : KEPUTUSAN ---
	pdf.AddPage()

	// Kop Surat
	// Tambahkan Logo Jatim di kiri atas (x: 20, y: 15, width: 25, height: 25)
	// Kita asumsikan logo ada di root backend dengan nama "logo-jatim.png"
	if _, err := os.Stat("logo-jatim.png"); err == nil {
		pdf.ImageOptions("logo-jatim.png", 20, 15, 23, 27, false, fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}, 0, "")
	}

	pdf.SetFont("Helvetica", "B", 14)
	pdf.CellFormat(0, 6, "PEMERINTAH PROVINSI JAWA TIMUR", "", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(0, 8, "DINAS PENDIDIKAN", "", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 5, "Jalan Gentengkali Nomor 33, Surabaya, Jawa Timur 60275", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "Telepon (031) 5342706-5342707-5342708, Faksimile (031) 5324912", "", 1, "C", false, 0, "")
	
	// Geser garis bawah agar tidak terlalu menempel dengan teks
	pdf.SetLineWidth(1.0)
	pdf.Line(20, 45, 190, 45)
	pdf.SetLineWidth(0.3)
	pdf.Line(20, 46.5, 190, 46.5)
	pdf.Ln(12) // Tambah spacing setelah garis

	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(0, 5, "KEPUTUSAN", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "KEPALA DINAS PENDIDIKAN PROVINSI JAWA TIMUR", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "NOMOR : 188.4/3834/101.1/2026", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "TENTANG", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "PENETAPAN PEMENANG OLIMPIADE OLAHRAGA SISWA NASIONAL (O2SN)", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "JENJANG SD/MI/SEDERAJAT", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "TINGKAT PROVINSI JAWA TIMUR TAHUN 2026", "", 1, "C", false, 0, "")
	pdf.Ln(8)

	// Helper MultiCell text
	renderRow := func(label string, number string, text string) {
		y := pdf.GetY()
		pdf.SetXY(20, y)
		pdf.SetFont("Helvetica", "", 10)
		pdf.CellFormat(25, 5, label, "", 0, "L", false, 0, "")
		
		// Hanya cetak titik dua (:) jika label tidak kosong
		if label != "" {
			pdf.CellFormat(5, 5, ":", "", 0, "C", false, 0, "")
		} else {
			pdf.CellFormat(5, 5, "", "", 0, "C", false, 0, "")
		}
		
		pdf.CellFormat(5, 5, number, "", 0, "L", false, 0, "")
		pdf.MultiCell(0, 5, text, "", "J", false)
		pdf.Ln(1)
	}

	renderRow("MENIMBANG", "1.", "Bahwa Pendidikan Nasional tidak hanya berfokus pada penguatan kompetensi akademik, tetapi juga pada pengembangan potensi nonakademik murid secara menyeluruh. Pendidikan olahraga memiliki peran strategis dalam pembentukan karakter, kesehatan jasmani, serta kompetensi sosial murid. Melalui integrasi nilai-nilai positif dalam kegiatan olahraga, pendidikan diharapkan mampu mencetak generasi yang sehat secara fisik, matang secara emosional dan sosial, serta berdaya saing.")
	renderRow("", "2.", "Bahwa dalam rangka menindaklanjuti hal tersebut, maka Dinas Pendidikan Provinsi Jawa Timur telah menyelenggarakan Olimpiade Olahraga Siswa Nasional (O2SN) jenjang SD/MI/Sederajat Tingkat Provinsi Jawa Timur Tahun 2026.")
	renderRow("", "3.", "Bahwa berdasarkan hasil penyelenggaraan Olimpiade Olahraga Siswa Nasional (O2SN) jenjang SD/MI/Sederajat Tingkat Provinsi Jawa Timur Tahun 2026 maka perlu ditetapkan hasil kejuaraan dengan Keputusan Kepala Dinas Pendidikan Provinsi Jawa Timur.")

	renderRow("MENGINGAT", "1.", "Undang-Undang No. 20 Tahun 2003 tentang Sistem Pendidikan Nasional.")
	renderRow("", "2.", "Undang-Undang Nomor 9 Tahun 2015 tentang Perubahan Kedua atas Undang-Undang Nomor 23 Tahun 2014 tentang Pemerintah Daerah.")
	renderRow("", "3.", "Mengatur kewenangan dan hubungan pusat-daerah dalam penyelenggaraan pendidikan.")
	renderRow("", "4.", "Undang-Undang Nomor 11 Tahun 2022 tentang Keolahragaan.")
	renderRow("", "5.", "Peraturan Presiden Republik Indonesia Nomor 86 Tahun 2021 tentang Desain Besar Olahraga Nasional (DBON).")
	renderRow("", "6.", "Peraturan Presiden Republik Indonesia Nomor 108 Tahun 2024 tentang Desain Besar Manajemen Talenta Nasional (DBMTN).")
	renderRow("", "7.", "Peraturan Menteri Pendidikan Nasional Nomor 34 Tahun 2006 tentang Pembinaan Prestasi Peserta Didik yang Memiliki Potensi Kecerdasan dan/ Bakat Istimewa.")
	renderRow("", "8.", "Peraturan Menteri Pendidikan Nasional Nomor 39 Tahun 2008 tentang Pembinaan Kesiswaan.")
	renderRow("", "9.", "Peraturan Menteri Pendidikan dan Kebudayaan Nomor 87 Tahun 2017 tentang Penguatan Pendidikan Karakter Menjadi dasar penguatan karakter peserta didik termasuk dalam kegiatan olahraga.")
	renderRow("", "10.", "Peraturan Menteri Pendidikan Dasar dan Menengah Republik Indonesia Nomor 26 Tahun 2025 tentang Standar Pengelolaan pada Pendidikan Anak Usia Dini, Jenjang Pendidikan Dasar, dan Jenjang Pendidikan Menengah.")
	renderRow("", "11.", "Panduan Teknis Olimpiade Olahraga Siswa Nasional (O2SN) Jenjang Sekolah Dasar (SD) yang diterbitkan oleh Balai Pengembangan Talenta Indonesia Kementerian Pendidikan Dasar dan Menengah Tahun 2026.")
	renderRow("", "12.", "Berita Acara Pemenang dari masing-masing jenis cabang olahraga yang keabsahannya dipertanggung jawabkan oleh Ketua Juri dan para anggotanya.")

	pdf.Ln(4)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(0, 6, "MEMUTUSKAN", "", 1, "C", false, 0, "")
	pdf.Ln(4)

	renderRow("MENETAPKAN", "", "KEPUTUSAN KEPALA DINAS PENDIDIKAN PROVINSI JAWA TIMUR TENTANG PENETAPAN PEMENANG OLIMPIADE OLAHRAGA SISWA NASIONAL (O2SN) JENJANG SD/MI/SEDERAJAT TINGKAT PROVINSI JAWA TIMUR TAHUN 2026.")
	pdf.Ln(2)

	// Diktum mengikuti langsung (tanpa page break paksa) agar tidak ada
	// ruang kosong besar di bawah blok MENETAPKAN.
	renderRow("Pertama", ":", "Nama-nama yang tercantum dalam lampiran Keputusan ini adalah Juara Olimpiade Olahraga Siswa Nasional (O2SN) jenjang SD/MI/Sederajat Tingkat Provinsi Jawa Timur Tahun 2026 pada masing-masing cabang olahraga. Dan pemenang tingkat Provinsi Jawa Timur sebagaimana dimaksud pada diktum Kesatu diberi penghargaan dalam bentuk sebagai berikut:\n1. Bagi juara I, II dan III serta III Bersama, mendapatkan medali dan piagam penghargaan.\n2. Bagi juara Harapan I, Harapan II dan Harapan III, mendapatkan piagam penghargaan.")
	renderRow("Kedua", ":", "Juara yang dikirim sebagai peserta Olimpiade Olahraga Siswa Nasional (O2SN) jenjang SD/MI/Sederajat Tingkat Nasional Tahun 2026 adalah peringkat I yang diperoleh dalam seleksi Olimpiade Olahraga Siswa Nasional (O2SN) jenjang SD/MI/Sederajat Tingkat Provinsi Jawa Timur Tahun 2026 yang Namanya telah terdaftar di web Puspresnas. Jika peringkat I tidak terdaftar di web Puspresnas atau pernah mendapatkan juara I, II dan III pada kejuaraan nasional, maka juara yang akan dikirim Adalah peringkat II dan seterusnya.")
	renderRow("Ketiga", ":", "Jika di kemudian hari terdapat kekeliruan dalam penetapan keputusan ini, akan diadakan perbaikan seperlunya.")
	renderRow("Keempat", ":", "Keputusan ini berlaku pada tanggal ditetapkan.")

	// Diktum dan blok tanda tangan disusun rapat agar keduanya muat dalam
	// satu halaman. Jika ruang tidak cukup (jaga-jaga), pindah ke halaman baru.
	if pdf.GetY()+85 > 277 {
		pdf.AddPage()
	} else {
		pdf.Ln(3)
	}
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "Ditetapkan di : Surabaya", "", 1, "L", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "Pada Tanggal : 3 Juli 2026", "", 1, "L", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.Line(120, pdf.GetY(), 190, pdf.GetY())
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "KEPALA DINAS PENDIDIKAN", "", 1, "L", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "PROVINSI JAWA TIMUR", "", 1, "L", false, 0, "")
	pdf.Ln(10)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "ARIES AGUNG PAEWAI", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "Pembina Utama Madya (IV/d)", "", 1, "L", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "NIP. 197604171995111001", "", 1, "L", false, 0, "")

	pdf.Ln(3)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(0, 5, "Tembusan :", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 5, "Yth. 1. Gubernur Provinsi Jawa Timur;", "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, "       2. Pusat Prestasi Nasional, Kemendikdasmen;", "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, "       3. Kepala Dinas Pendidikan Kabupaten/Kota se Jawa Timur;", "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, "       4. Kepala Sekolah yang bersangkutan untuk diketahui dan dilaksanakan;", "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, "       5. Arsip.", "", 1, "L", false, 0, "")

	// --- HALAMAN LAMPIRAN ---
	pdf.AddPage()
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(20, 5, "Lampiran I :", "", 0, "L", false, 0, "")
	pdf.MultiCell(0, 5, "Surat Keputusan Kepala Dinas Pendidikan\nProvinsi Jawa Timur", "", "L", false)
	pdf.CellFormat(20, 5, "Nomor", "", 0, "L", false, 0, "")
	pdf.CellFormat(0, 5, ": 188.4/3834/101.1/2026", "", 1, "L", false, 0, "")
	pdf.CellFormat(20, 5, "Tanggal", "", 0, "L", false, 0, "")
	pdf.CellFormat(0, 5, ": 3 Juli 2026", "", 1, "L", false, 0, "")
	pdf.Ln(10)

	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(0, 5, "DAFTAR PEMENANG OLIMPIADE OLAHRAGA SISWA NASIONAL", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "JENJANG SD/MI/SEDERAJAT", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "TINGKAT PROVINSI JAWA TIMUR TAHUN 2026", "", 1, "C", false, 0, "")
	pdf.Ln(10)

	// Tabel
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetLineWidth(0.3)
	// Header Tabel (Width Total: 180 = No(8) + Cbg(30) + Juara(18) + Kat(27) + Nama(35) + Sekolah(35) + Kab(27))
	pdf.CellFormat(8, 10, "No", "1", 0, "C", false, 0, "")
	pdf.CellFormat(30, 10, "Cabang olahraga", "1", 0, "C", false, 0, "")
	pdf.CellFormat(18, 10, "Juara", "1", 0, "C", false, 0, "")
	pdf.CellFormat(27, 10, "Kategori", "1", 0, "C", false, 0, "")
	pdf.CellFormat(35, 10, "Nama siswa", "1", 0, "C", false, 0, "")
	pdf.CellFormat(35, 10, "Asal sekolah", "1", 0, "C", false, 0, "")
	pdf.CellFormat(27, 10, "Kab/kota", "1", 1, "C", false, 0, "")

	pdf.SetFont("Helvetica", "", 8)

	type renderItem struct {
		Juara string
		Kat   string
		Nama  string
		Sek   string
		Kab   string
	}

	nomor := 1
	for _, cbg := range cabangList {
		var juara models.Juara
		if err := h.DB.Collection("juara").FindOne(ctx, bson.M{"cabang_lomba_id": cbg.ID}).Decode(&juara); err != nil {
			continue // skip cabang yg belum di set juaranya
		}

		var items []renderItem

		pids := []struct {
			Label string
			ID    primitive.ObjectID
		}{
			{"Juara 1", juara.Juara1},
			{"Juara 2", juara.Juara2},
			{"Juara 3", juara.Juara3},
			{"Harapan 1", juara.Harapan1},
			{"Harapan 2", juara.Harapan2},
			{"Harapan 3", juara.Harapan3},
		}

		for _, p := range pids {
			if p.ID.IsZero() {
				continue
			}
			var pes models.Peserta
			if err := h.DB.Collection("peserta").FindOne(ctx, bson.M{"_id": p.ID}).Decode(&pes); err != nil {
				continue
			}
			var sek models.Sekolah
			sekolahStr := "-"
			kabStr := "-"
			if err := h.DB.Collection("sekolah").FindOne(ctx, bson.M{"_id": pes.SekolahID}).Decode(&sek); err == nil {
				sekolahStr = sek.NamaSekolah
				kabStr = sek.KabupatenKota
			}
			items = append(items, renderItem{
				Juara: p.Label,
				Kat:   cbg.NamaCabang, // atau kategori jk ada
				Nama:  pes.NamaLengkap,
				Sek:   sekolahStr,
				Kab:   kabStr,
			})
		}

		if len(items) == 0 { continue }

		for i, item := range items {
			// No & Cabang di-merge (ditampilkan di baris pertama saja per cabang)
			if i == 0 {
				pdf.CellFormat(8, 8, fmt.Sprintf("%d", nomor), "LTR", 0, "C", false, 0, "")
				pdf.CellFormat(30, 8, truncate(cbg.NamaCabang, 25), "LTR", 0, "L", false, 0, "")
			} else if i == len(items)-1 {
				pdf.CellFormat(8, 8, "", "LBR", 0, "C", false, 0, "")
				pdf.CellFormat(30, 8, "", "LBR", 0, "L", false, 0, "")
			} else {
				pdf.CellFormat(8, 8, "", "LR", 0, "C", false, 0, "")
				pdf.CellFormat(30, 8, "", "LR", 0, "L", false, 0, "")
			}

			pdf.CellFormat(18, 8, item.Juara, "1", 0, "C", false, 0, "")
			pdf.CellFormat(27, 8, truncate(item.Kat, 15), "1", 0, "C", false, 0, "")
			pdf.CellFormat(35, 8, truncate(item.Nama, 20), "1", 0, "L", false, 0, "")
			pdf.CellFormat(35, 8, truncate(item.Sek, 20), "1", 0, "L", false, 0, "")
			pdf.CellFormat(27, 8, truncate(item.Kab, 15), "1", 1, "L", false, 0, "")
		}
		nomor++
	}

	pdf.Ln(8)
	// TTD di lampiran
	pdf.SetXY(120, pdf.GetY())
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(80, 5, "KEPALA DINAS PENDIDIKAN", "", 1, "C", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "PROVINSI JAWA TIMUR", "", 1, "C", false, 0, "")
	pdf.Ln(14)
	pdf.SetXY(120, pdf.GetY())
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(80, 5, "ARIES AGUNG PAEWAI", "", 1, "C", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(80, 5, "Pembina Utama Madya (IV/d)", "", 1, "C", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "NIP. 197604171995111001", "", 1, "C", false, 0, "")

	filename := fmt.Sprintf("SK-Juara-Global-%d.pdf", time.Now().Year())
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	pdf.Output(c.Writer)
}

// ── Template Resmi (Kop Surat Dinas Pendidikan Jatim) ──

// drawKopSurat — kop surat resmi: logo, nama instansi, alamat, garis ganda.
func drawKopSurat(pdf *fpdf.Fpdf) {
	// Tambahkan Logo Jatim di kiri atas (x: 20, y: 15, width: 23, height: 27)
	// Kita asumsikan logo ada di root backend dengan nama "logo-jatim.png"
	if _, err := os.Stat("logo-jatim.png"); err == nil {
		pdf.ImageOptions("logo-jatim.png", 20, 15, 23, 27, false, fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}, 0, "")
	}

	pdf.SetFont("Helvetica", "B", 14)
	pdf.CellFormat(0, 6, "PEMERINTAH PROVINSI JAWA TIMUR", "", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "B", 18)
	pdf.CellFormat(0, 8, "DINAS PENDIDIKAN", "", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 5, "Jalan Gentengkali Nomor 33, Surabaya, Jawa Timur 60275", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "Telepon (031) 5342706-5342707-5342708, Faksimile (031) 5324912", "", 1, "C", false, 0, "")

	// Geser garis bawah agar tidak terlalu menempel dengan teks
	pdf.SetLineWidth(1.0)
	pdf.Line(20, 45, 190, 45)
	pdf.SetLineWidth(0.3)
	pdf.Line(20, 46.5, 190, 46.5)
	pdf.Ln(12)
}

// renderSKRow — baris "LABEL : nomor teks" dengan wrap, seperti format SK resmi.
func renderSKRow(pdf *fpdf.Fpdf, label string, number string, text string) {
	y := pdf.GetY()
	pdf.SetXY(20, y)
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(25, 5, label, "", 0, "L", false, 0, "")

	// Hanya cetak titik dua (:) jika label tidak kosong
	if label != "" {
		pdf.CellFormat(5, 5, ":", "", 0, "C", false, 0, "")
	} else {
		pdf.CellFormat(5, 5, "", "", 0, "C", false, 0, "")
	}

	pdf.CellFormat(5, 5, number, "", 0, "L", false, 0, "")
	pdf.MultiCell(0, 5, text, "", "J", false)
	pdf.Ln(2)
}

// ttdKepalaDinas — blok tanda tangan Kepala Dinas (di kanan, rata tengah).
func ttdKepalaDinas(pdf *fpdf.Fpdf) {
	pdf.Ln(8)
	pdf.SetXY(120, pdf.GetY())
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(80, 5, "KEPALA DINAS PENDIDIKAN", "", 1, "C", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "PROVINSI JAWA TIMUR", "", 1, "C", false, 0, "")
	pdf.Ln(14)
	pdf.SetXY(120, pdf.GetY())
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(80, 5, "ARIES AGUNG PAEWAI", "", 1, "C", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(80, 5, "Pembina Utama Madya (IV/d)", "", 1, "C", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "NIP. 197604171995111001", "", 1, "C", false, 0, "")
}

// ttdKepalaDinasDitetapkan — blok tanda tangan dengan tempat & tanggal penetapan.
func ttdKepalaDinasDitetapkan(pdf *fpdf.Fpdf) {
	pdf.Ln(4)
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "Ditetapkan di : Surabaya", "", 1, "L", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "Pada Tanggal : 3 Juli 2026", "", 1, "L", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.Line(120, pdf.GetY(), 190, pdf.GetY())
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "KEPALA DINAS PENDIDIKAN", "", 1, "L", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "PROVINSI JAWA TIMUR", "", 1, "L", false, 0, "")
	pdf.Ln(14)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "ARIES AGUNG PAEWAI", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "Pembina Utama Madya (IV/d)", "", 1, "L", false, 0, "")
	pdf.SetXY(120, pdf.GetY())
	pdf.CellFormat(80, 5, "NIP. 197604171995111001", "", 1, "L", false, 0, "")
}

// tembusanSK — daftar tembusan standar SK.
func tembusanSK(pdf *fpdf.Fpdf) {
	pdf.Ln(6)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(0, 5, "Tembusan :", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 5, "Yth. 1. Gubernur Provinsi Jawa Timur;", "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, "       2. Pusat Prestasi Nasional, Kemendikdasmen;", "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, "       3. Kepala Dinas Pendidikan Kabupaten/Kota se Jawa Timur;", "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, "       4. Kepala Sekolah yang bersangkutan untuk diketahui dan dilaksanakan;", "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, "       5. Arsip.", "", 1, "L", false, 0, "")
}

// lampiranHeader — blok "Lampiran I : SK Kepala Dinas Pendidikan ... Nomor/Tanggal".
func lampiranHeader(pdf *fpdf.Fpdf, nomorSK string, tanggal string) {
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(20, 5, "Lampiran I :", "", 0, "L", false, 0, "")
	pdf.MultiCell(0, 5, "Surat Keputusan Kepala Dinas Pendidikan\nProvinsi Jawa Timur", "", "L", false)
	pdf.CellFormat(20, 5, "Nomor", "", 0, "L", false, 0, "")
	pdf.CellFormat(0, 5, ": "+nomorSK, "", 1, "L", false, 0, "")
	pdf.CellFormat(20, 5, "Tanggal", "", 0, "L", false, 0, "")
	pdf.CellFormat(0, 5, ": "+tanggal, "", 1, "L", false, 0, "")
	pdf.Ln(10)
}

// ── Helpers ──

func (h *Handler) parseCabangParam(c *gin.Context) (primitive.ObjectID, models.CabangLomba, error) {
	cabangIDHex := c.Query("cabang_lomba_id")
	if cabangIDHex == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cabang_lomba_id diperlukan"})
		return primitive.NilObjectID, models.CabangLomba{}, fmt.Errorf("missing")
	}
	cabangID, err := primitive.ObjectIDFromHex(cabangIDHex)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cabang_lomba_id tidak valid"})
		return primitive.NilObjectID, models.CabangLomba{}, err
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	var cabang models.CabangLomba
	if err := h.DB.Collection("cabang_lomba").FindOne(ctx, bson.M{"_id": cabangID}).Decode(&cabang); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cabang lomba tidak ditemukan"})
		return primitive.NilObjectID, models.CabangLomba{}, err
	}
	return cabangID, cabang, nil
}

func statusLabel(s string) string {
	switch s {
	case "valid":
		return "VALID"
	case "tidak_valid":
		return "TIDAK VALID"
	case "perlu_verifikasi":
		return "PERLU VERIFIKASI"
	case "kurang_syarat":
		return "KURANG SYARAT"
	default:
		return "MENUNGGU"
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func sanitizeFilename(s string) string {
	result := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
			result = append(result, ch)
		} else if ch == ' ' {
			result = append(result, '-')
		}
	}
	return string(result)
}

func namaHariID(d time.Weekday) string {
	return [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}[d]
}

func namaBulanID(m time.Month) string {
	return [...]string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}[m]
}

