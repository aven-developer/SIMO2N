package services

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// GeneratePesertaExcel — padanan App\Exports\PesertaExport.php.
func GeneratePesertaExcel(rows []LaporanRow) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Peserta"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{
		"Nama Peserta", "NISN", "Sekolah", "Kabupaten/Kota", "Cabang Lomba",
		"Nama Pelatih", "No. HP Pelatih", "Status Verifikasi", "Catatan",
	}
	
	// Set column widths for better readability
	f.SetColWidth(sheet, "A", "A", 30) // Nama Peserta
	f.SetColWidth(sheet, "B", "B", 15) // NISN
	f.SetColWidth(sheet, "C", "C", 35) // Sekolah
	f.SetColWidth(sheet, "D", "D", 20) // Kab/Kota
	f.SetColWidth(sheet, "E", "E", 20) // Cabang Lomba
	f.SetColWidth(sheet, "F", "F", 25) // Nama Pelatih
	f.SetColWidth(sheet, "G", "G", 20) // No. HP Pelatih
	f.SetColWidth(sheet, "H", "H", 20) // Status
	f.SetColWidth(sheet, "I", "I", 40) // Catatan

	// Header Style (Corporate Blue)
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"1A3C7B"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "CBD5E1", Style: 1},
			{Type: "right", Color: "CBD5E1", Style: 1},
			{Type: "top", Color: "CBD5E1", Style: 1},
			{Type: "bottom", Color: "CBD5E1", Style: 1},
		},
	})
	
	// Data Style
	dataStyle, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "E2E8F0", Style: 1},
			{Type: "right", Color: "E2E8F0", Style: 1},
			{Type: "bottom", Color: "E2E8F0", Style: 1},
		},
	})

	for col, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	for i, r := range rows {
		rowIdx := i + 2
		values := []any{
			r.NamaLengkap, r.Nisn, orDash(r.NamaSekolah), orDash(r.KabupatenKota),
			orDash(r.NamaCabang), orDash(r.NamaPelatih), orDash(r.NoHpPelatih),
			formatStatus(r.StatusVerifikasi), orDash(r.Catatan),
		}
		for col, v := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, rowIdx)
			f.SetCellValue(sheet, cell, v)
			f.SetCellStyle(sheet, cell, cell, dataStyle)
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// RiwayatJuaraImportRow — satu baris hasil parsing file impor, padanan
// hasil ToCollection di App\Imports\RiwayatJuaraImport.php.
type RiwayatJuaraImportRow struct {
	Nisn         string
	NamaLengkap  string
	TanggalLahir *time.Time
	Tingkat      string
	Tahun        int
	CabangLomba  string
	Peringkat    string
	SumberData   string
}

// ParseRiwayatJuaraExcel membaca file .xlsx impor riwayat juara. Format
// kolom yang diharapkan (heading row, huruf kecil/underscore) sama persis
// dengan versi Laravel:
// nisn | nama_lengkap | tanggal_lahir | tingkat | tahun | cabang_lomba | peringkat | sumber_data
func ParseRiwayatJuaraExcel(fileBytes []byte) ([]RiwayatJuaraImportRow, []string, error) {
	f, err := excelize.OpenReader(bytes.NewReader(fileBytes))
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	var allResults []RiwayatJuaraImportRow
	var allErrs []string

	for _, sheet := range f.GetSheetList() {
		allRows, err := f.GetRows(sheet)
		if err != nil {
			continue
		}
		if len(allRows) == 0 {
			continue
		}
		results, errs, parseErr := parseRiwayatJuaraRows(allRows)
		if parseErr != nil {
			allErrs = append(allErrs, fmt.Sprintf("Sheet \"%s\": %s", sheet, parseErr.Error()))
			continue
		}
		allResults = append(allResults, results...)
		allErrs = append(allErrs, errs...)
	}

	return allResults, allErrs, nil
}

// ParseRiwayatJuaraCSV membaca file .csv impor riwayat juara. Mendukung
// pemisah koma (,) maupun titik-koma (;) — pemisah titik-koma umum dipakai
// Excel regional Indonesia. Format kolom sama dengan versi .xlsx.
func ParseRiwayatJuaraCSV(fileBytes []byte) ([]RiwayatJuaraImportRow, []string, error) {
	fileBytes = bytes.TrimPrefix(fileBytes, []byte{0xEF, 0xBB, 0xBF}) // buang UTF-8 BOM

	delimiter := detectCSVDelimiter(fileBytes)

	reader := csv.NewReader(bytes.NewReader(fileBytes))
	reader.Comma = delimiter
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1 // toleransi jumlah kolom berbeda per baris

	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(records) == 0 {
		return nil, nil, nil
	}

	return parseRiwayatJuaraRows(records)
}

// detectCSVDelimiter memilih pemisah dengan menghitung koma vs titik-koma
// pada baris pertama (baris header). Tab juga dideteksi sebagai cadangan.
// detectCSVDelimiter menebak pemisah (, ; atau tab) dengan menghitung
// kemunculan di 10 baris pertama agar tahan terhadap baris judul yang
// tidak mengandung pemisah apa pun.
func detectCSVDelimiter(fileBytes []byte) rune {
	commas, semicolons, tabs := 0, 0, 0
	for i, line := range bytes.Split(fileBytes, []byte{'\n'}) {
		if i >= 10 {
			break
		}
		commas += bytes.Count(line, []byte{','})
		semicolons += bytes.Count(line, []byte{';'})
		tabs += bytes.Count(line, []byte{'\t'})
	}
	switch {
	case semicolons > commas && semicolons > tabs:
		return ';'
	case tabs > commas && tabs > semicolons:
		return '\t'
	default:
		return ','
	}
}

// parseRiwayatJuaraRows memvalidasi baris data (sudah termasuk header pada
// indeks 0) menjadi []RiwayatJuaraImportRow. Logika ini dipakai bersama
// untuk hasil parse .xlsx maupun .csv.
//
// Header file tidak harus persis "nama_lengkap" — kolom dikenali secara
// fleksibel (huruf besar/kecil, spasi, underscore, dsb.), misalnya
// "Nama Lengkap", "NISN", "Tanggal Lahir", "Cabang Lomba", "Peringkat",
// "Sumber Data", "No" (diabaikan). Baris judul di atas header juga dilewati.
func parseRiwayatJuaraRows(allRows [][]string) ([]RiwayatJuaraImportRow, []string, error) {
	headerIdx := findRiwayatHeaderRow(allRows)
	if headerIdx < 0 {
		return nil, nil, fmt.Errorf(
			"tidak ada baris header yang dikenali. Gunakan header: nisn | nama_lengkap | tanggal_lahir | tingkat | tahun | cabang_lomba | peringkat | sumber_data (atau ejaan Indonesia seperti \"Nama Lengkap\", \"Cabang Lomba\", \"Tanggal Lahir\")",
		)
	}

	header := allRows[headerIdx]
	colIndex := map[string]int{}
	var unknownHeader []string
	for i, h := range header {
		canon := normalizeRiwayatHeader(h)
		if canon == "" {
			if strings.TrimSpace(h) != "" {
				unknownHeader = append(unknownHeader, strings.TrimSpace(h))
			}
			continue
		}
		if _, exists := colIndex[canon]; !exists {
			colIndex[canon] = i
		}
	}

	// Kolom wajib yang harus dapat dikenali dari header file.
	required := []string{"nama_lengkap", "cabang_lomba", "tahun"}
	var missing []string
	for _, key := range required {
		if _, ok := colIndex[key]; !ok {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		detail := ""
		if len(unknownHeader) > 0 {
			detail = fmt.Sprintf(" Header yang belum dikenali: %q.", unknownHeader)
		}
		return nil, nil, fmt.Errorf(
			"kolom yang dibutuhkan tidak ditemukan di file: %s.%s Gunakan header: nisn | nama_lengkap | tanggal_lahir | tingkat | tahun | cabang_lomba | peringkat | sumber_data (atau ejaan Indonesia seperti \"Nama Lengkap\", \"Cabang Lomba\", \"Tanggal Lahir\")",
			strings.Join(missing, ", "), detail,
		)
	}

	get := func(row []string, key string) string {
		idx, ok := colIndex[key]
		if !ok || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	var results []RiwayatJuaraImportRow
	var errs []string

	for i, row := range allRows[headerIdx+1:] {
		rowNum := headerIdx + i + 2
		nama := get(row, "nama_lengkap")
		cabang := get(row, "cabang_lomba")
		tahunStr, tingkatGabungan := getTahunTingkat(row, get)

		if nama == "" {
			continue // sama seperti versi Laravel: baris tanpa nama_lengkap dilewati
		}
		if cabang == "" {
			errs = append(errs, fmt.Sprintf("Baris %d: cabang_lomba wajib diisi.", rowNum))
			continue
		}
		tahun, err := strconv.Atoi(tahunStr)
		if err != nil {
			errs = append(errs, fmt.Sprintf("Baris %d: tahun harus berupa angka.", rowNum))
			continue
		}

		tingkat := "nasional"
		if tingkatGabungan != "" {
			tingkat = tingkatGabungan
		} else if strings.ToLower(get(row, "tingkat")) == "internasional" {
			tingkat = "internasional"
		}

		var tglLahir *time.Time
		if tglStr := get(row, "tanggal_lahir"); tglStr != "" {
			if parsed := parseRiwayatTglLahir(tglStr); parsed != nil {
				tglLahir = parsed
			}
		}

		sumberData := get(row, "sumber_data")
		if sumberData == "" {
			sumberData = "Impor Excel/CSV"
		}

		results = append(results, RiwayatJuaraImportRow{
			Nisn:         get(row, "nisn"),
			NamaLengkap:  nama,
			TanggalLahir: tglLahir,
			Tingkat:      tingkat,
			Tahun:        tahun,
			CabangLomba:  cabang,
			Peringkat:    get(row, "peringkat"),
			SumberData:   sumberData,
		})
	}

	return results, errs, nil
}

// findRiwayatHeaderRow mencari baris header pada beberapa baris pertama
// (file kadang diawali baris judul, kop surat, atau keterangan). Baris
// dianggap header bila memuat minimal 2 kolom yang dikenali.
func findRiwayatHeaderRow(allRows [][]string) int {
	maxScan := len(allRows)
	if maxScan > 20 {
		maxScan = 20
	}
	for i := 0; i < maxScan; i++ {
		known := 0
		for _, cell := range allRows[i] {
			if normalizeRiwayatHeader(cell) != "" {
				known++
			}
		}
		if known >= 2 {
			return i
		}
	}
	return -1
}

// normalizeRiwayatHeader memetakan ejaan header apa pun ke kunci kanonikal
// (nama_lengkap, cabang_lomba, dst.). Mengembalikan "" untuk kolom yang
// diabaikan seperti "No"/"Nomor".
func normalizeRiwayatHeader(h string) string {
	norm := strings.ToLower(h)
	norm = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, norm)

	alias := map[string]string{
		"nisn":             "nisn",
		"nonisn":           "nisn",
		"nomornisn":        "nisn",
		"nis":              "nisn",
		"nomorinduk":       "nisn",
		"nomorinduksiswa":  "nisn",
		"noinduk":          "nisn",
		"noinduksiswa":     "nisn",
		"induksiswa":       "nisn",
		"induk":            "nisn",
		"nisnsiswa":        "nisn",
		"nisnatlet":        "nisn",
		"id":               "nisn",
		"nomorid":          "nisn",
		"nomor":            "",
		"no":               "",
		"urut":             "",
		"namalengkap":      "nama_lengkap",
		"nama":             "nama_lengkap",
		"namapeserta":      "nama_lengkap",
		"namaatlet":        "nama_lengkap",
		"namasiswa":        "nama_lengkap",
		"peserta":          "nama_lengkap",
		"atlet":            "nama_lengkap",
		"siswa":            "nama_lengkap",
		"tanggallahir":     "tanggal_lahir",
		"tgllahir":         "tanggal_lahir",
		"tgl":              "tanggal_lahir",
		"lahir":            "tanggal_lahir",
		"ttl":              "tanggal_lahir",
		"tanggaltl":        "tanggal_lahir",
		"tingkat":          "tingkat",
		"level":            "tingkat",
		"tingkatlomba":     "tingkat",
		"tingkatperistiwa": "tingkat",
		"levelkompetisi":   "tingkat",
		"tahun":            "tahun",
		"tahunlomba":       "tahun",
		"tahunperistiwa":   "tahun",
		"tahunkompetisi":   "tahun",
		"tahunprestasi":    "tahun",
		"tahuntingkat":     "tahun_tingkat",
		"tahuntingkatlomba": "tahun_tingkat",
		"cabanglomba":      "cabang_lomba",
		"cabang":           "cabang_lomba",
		"cabor":            "cabang_lomba",
		"cabangolahraga":   "cabang_lomba",
		"olahraga":         "cabang_lomba",
		"event":            "cabang_lomba",
		"kejuaraan":        "cabang_lomba",
		"lomba":            "cabang_lomba",
		"peringkat":        "peringkat",
		"hasil":            "peringkat",
		"medali":           "peringkat",
		"juara":            "peringkat",
		"prestasi":         "peringkat",
		"posisi":           "peringkat",
		"sumberdata":       "sumber_data",
		"sumber":           "sumber_data",
		"sumberinformasi":  "sumber_data",
		"ket":              "sumber_data",
		"keterangan":       "sumber_data",
	}
	if canon, ok := alias[norm]; ok {
		return canon
	}
	return ""
}

// getTahunTingkat mengambil nilai tahun dari kolom "tahun" biasa, atau
// dari kolom gabungan seperti "Tahun / Tingkat" berisi "2025 / internasional".
func getTahunTingkat(row []string, get func([]string, string) string) (string, string) {
	if v := get(row, "tahun"); v != "" {
		return v, ""
	}
	v := get(row, "tahun_tingkat")
	if v == "" {
		return "", ""
	}
	parts := strings.FieldsFunc(v, func(r rune) bool { return r == '/' || r == '|' || r == '-' || r == '–' })
	if len(parts) == 0 {
		return "", ""
	}
	tahun := strings.TrimSpace(parts[0])
	tingkat := ""
	if len(parts) > 1 {
		tingkat = strings.ToLower(strings.TrimSpace(parts[1]))
		if tingkat != "internasional" && tingkat != "nasional" {
			tingkat = ""
		}
	}
	return tahun, tingkat
}

// parseRiwayatTglLahir menerima beberapa format tanggal umum (ISO yyyy-mm-dd,
// dd-mm-yyyy, dd/mm/yyyy) untuk fleksibilitas impor dari xlsx/csv.
func parseRiwayatTglLahir(s string) *time.Time {
	for _, layout := range []string{
		"2006-01-02",
		"2006/01/02",
		"20060102",
		"02-01-2006",
		"02/01/2006",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return &t
		}
	}
	return nil
}

// ===========================================================================
// PARSER IMPOR PESERTA (xlsx/csv)
// ===========================================================================

// PesertaImportRow — satu baris hasil parsing file impor peserta.
type PesertaImportRow struct {
	Nisn               string
	NamaLengkap        string
	Nik                string
	TanggalLahir       string
	JenisKelamin       string
	AsalSekolah        string
	AsalKabKota        string
	CabangLomba        string
	PelatihNamaLengkap string
	PelatihNipNuptk    string
	PelatihNoHp        string
	PelatihNoSertifikat string
}

func ParsePesertaExcel(fileBytes []byte) ([]PesertaImportRow, []string, error) {
	f, err := excelize.OpenReader(bytes.NewReader(fileBytes))
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	var allResults []PesertaImportRow
	var allErrs []string

	for _, sheet := range f.GetSheetList() {
		rows, err := f.GetRows(sheet)
		if err != nil || len(rows) == 0 {
			continue
		}
		results, errs, parseErr := parsePesertaRows(rows)
		if parseErr != nil {
			allErrs = append(allErrs, fmt.Sprintf("Sheet \"%s\": %s", sheet, parseErr.Error()))
			continue
		}
		allResults = append(allResults, results...)
		allErrs = append(allErrs, errs...)
	}

	return allResults, allErrs, nil
}

// ParsePesertaCSV membaca file .csv impor peserta. Mendukung pemisah koma
// maupun titik-koma serta BOM UTF-8.
func ParsePesertaCSV(fileBytes []byte) ([]PesertaImportRow, []string, error) {
	fileBytes = bytes.TrimPrefix(fileBytes, []byte{0xEF, 0xBB, 0xBF})

	delimiter := detectCSVDelimiter(fileBytes)

	reader := csv.NewReader(bytes.NewReader(fileBytes))
	reader.Comma = delimiter
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(records) == 0 {
		return nil, nil, nil
	}
	return parsePesertaRows(records)
}

// parsePesertaRows memvalidasi baris data (baris header dicari otomatis di
// 6 baris pertama agar tahan judul tabel di atasnya) menjadi baris valid.
func parsePesertaRows(allRows [][]string) ([]PesertaImportRow, []string, error) {
	headerIdx := findPesertaHeaderRow(allRows)
	if headerIdx < 0 {
		return nil, nil, fmt.Errorf(
			"tidak ada baris header yang dikenali. Header wajib: nisn | nama_lengkap | cabang_lomba (opsional: nik | tanggal_lahir | jenis_kelamin | asal_sekolah | asal_kabkota | pelatih_nama_lengkap | pelatih_nip_nuptk | pelatih_no_hp)",
		)
	}

	header := allRows[headerIdx]
	colIndex := map[string]int{}
	for i, h := range header {
		canon := normalizePesertaHeader(h)
		if canon == "" && headerTerlihatData(h) {
			// Header kosong atau berisi DATA (bukan nama kolom) — mis. judul
			// tabel digabung sehingga baris header di kolom itu berisi
			// "2015-03-14" / "Perempuan". Cari nama kolom pada baris-baris
			// di atas (judul tabel sering meletakkan nama kolom di baris judul).
			for up := headerIdx - 1; up >= 0 && headerIdx-up <= 6; up-- {
				if i < len(allRows[up]) {
					if c := normalizePesertaHeader(allRows[up][i]); c != "" {
						canon = c
						break
					}
				}
			}
		}
		if canon == "" {
			continue
		}
		if _, exists := colIndex[canon]; !exists {
			colIndex[canon] = i
		}
	}

	var missing []string
	for _, key := range []string{"nama_lengkap", "nisn", "cabang_lomba"} {
		if _, ok := colIndex[key]; !ok {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		detail := ""
		if headerIdx >= 0 {
			detail = fmt.Sprintf(" Baris header terdeteksi: %q.", allRows[headerIdx])
		}
		return nil, nil, fmt.Errorf(
			"kolom wajib tidak ditemukan di file: %s.%s Gunakan header: nisn | nama_lengkap | cabang_lomba (atau ejaan Indonesia seperti \"Nama Lengkap\", \"NISN\", \"Cabang Lomba\")",
			strings.Join(missing, ", "), detail,
		)
	}

	get := func(row []string, key string) string {
		idx, ok := colIndex[key]
		if !ok || idx >= len(row) {
			return ""
		}
		val := strings.TrimSpace(row[idx])
		// Tanggal lahir JANGAN dinormalisasi angkanya — format "05/02/2010"
		// harus tetap utuh agar bisa diparsing sebagai tanggal.
		if key == "tanggal_lahir" {
			return val
		}
		return normalizeAngkaExcel(val)
	}

	var results []PesertaImportRow
	var errs []string

	for i, row := range allRows[headerIdx+1:] {
		rowNum := headerIdx + i + 2 // baris ke-1 di Excel

		nama := get(row, "nama_lengkap")
		if nama == "" {
			continue // baris kosong dilewati
		}

		nisn := get(row, "nisn")
		cabang := get(row, "cabang_lomba")
		if nisn == "" {
			errs = append(errs, fmt.Sprintf("Baris %d: NISN wajib diisi.", rowNum))
			continue
		}
		if cabang == "" {
			errs = append(errs, fmt.Sprintf("Baris %d: Cabang Lomba wajib diisi.", rowNum))
			continue
		}

		tgl := get(row, "tanggal_lahir")
		if tgl != "" && parseRiwayatTglLahir(tgl) == nil {
			errs = append(errs, fmt.Sprintf("Baris %d: format Tanggal Lahir \"%s\" tidak dikenali (gunakan YYYY-MM-DD, DD-MM-YYYY, atau DD/MM/YYYY).", rowNum, tgl))
			continue
		}

		jk := strings.ToLower(strings.TrimSpace(get(row, "jenis_kelamin")))
		switch jk {
		case "l", "laki", "laki2", "laki-laki", "laki laki", "pria", "lk", "m", "male", "cowok":
			jk = "L"
		case "p", "perempuan", "wanita", "pr", "cewek", "f", "female":
			jk = "P"
		default:
			jk = "L"
		}

		results = append(results, PesertaImportRow{
			Nisn:               nisn,
			NamaLengkap:        nama,
			Nik:                get(row, "nik"),
			TanggalLahir:       tgl,
			JenisKelamin:       jk,
			AsalSekolah:        get(row, "asal_sekolah"),
			AsalKabKota:        get(row, "asal_kabkota"),
			CabangLomba:        cabang,
			PelatihNamaLengkap: get(row, "pelatih_nama_lengkap"),
			PelatihNipNuptk:    get(row, "pelatih_nip_nuptk"),
			PelatihNoHp:        get(row, "pelatih_no_hp"),
			PelatihNoSertifikat: get(row, "pelatih_no_sertifikat"),
		})
	}

	return results, errs, nil
}

// findPesertaHeaderRow mencari baris header pada beberapa baris pertama file.
// Tidak lagi mengambil baris pertama yang sekadar memuat 2 kolom dikenal —
// baris judul/keterangan (mis. "PESERTA O2SN 2026" atau kop surat) sering
// memuat kata yang mirip kolom, sehingga salah dianggap header. Baris header
// dipilih berdasarkan skor: jumlah kolom yang dikenali + bonus 3 per kolom
// wajib (nama_lengkap, nisn, cabang_lomba). Baris header asli hampir selalu
// memuat ketiga kolom wajib, jadi skornya paling tinggi.
func findPesertaHeaderRow(allRows [][]string) int {
	maxScan := len(allRows)
	if maxScan > 50 {
		maxScan = 50
	}
	best := -1
	bestScore := 0
	for i := 0; i < maxScan; i++ {
		known := 0
		wajib := 0
		for _, cell := range allRows[i] {
			canon := normalizePesertaHeader(cell)
			if canon == "" {
				continue
			}
			known++
			switch canon {
			case "nama_lengkap", "nisn", "cabang_lomba":
				wajib++
			}
		}
		if known == 0 {
			continue
		}
		score := known*2 + wajib*3
		if score > bestScore {
			bestScore = score
			best = i
		}
	}
	return best
}

// normalizeAngkaExcel menormalkan nilai sel berupa angka panjang yang sering
// ditampilkan Excel dalam notasi ilmiah atau dengan pemisah ribuan/spasi,
// misalnya NIK (16 digit) atau NIP/NUPTK (18 digit), menjadi angka polos.
func normalizeAngkaExcel(v string) string {
	if v == "" {
		return v
	}
	
	// Hapus tanda petik (karena sering dipakai di Excel untuk memaksa format teks)
	v = strings.ReplaceAll(v, "'", "")
	v = strings.ReplaceAll(v, "`", "")
	v = strings.ReplaceAll(v, "\"", "")

	if strings.ContainsAny(v, "Ee") {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			v = strconv.FormatFloat(f, 'f', -1, 64)
		}
	}

	// Ambil HANYA angka (digit) dari string
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, v)

	// Jika jumlah angka memenuhi syarat minimal (misal 8 digit untuk NIK/HP/NISN), 
	// kembalikan hanya angkanya saja. Jika tidak, kembalikan teks aslinya.
	if len(digits) >= 8 {
		return digits
	}
	
	return v
}

// headerTerlihatData — true jika isi sel baris header tampak seperti DATA,
// bukan nama kolom: kosong, tanggal, atau nilai jenis kelamin panjang.
// Dipakai untuk fallback nama kolom ke baris di atasnya (kasus judul tabel
// yang digabung). Kolom seperti "No"/"Nomor" tidak dianggap data sehingga
// tidak ikut fallback.
func headerTerlihatData(h string) bool {
	trimmed := strings.TrimSpace(h)
	if trimmed == "" {
		return true
	}
	lower := strings.ToLower(trimmed)
	if strings.Contains(lower, "perempuan") || strings.Contains(lower, "laki") ||
		strings.Contains(lower, "wanita") || strings.Contains(lower, "pria") ||
		strings.Contains(lower, "cewek") || strings.Contains(lower, "cowok") {
		return true
	}
	allDigits := true
	for _, r := range trimmed {
		if r < '0' || r > '9' {
			allDigits = false
			break
		}
	}
	if allDigits && len(trimmed) >= 8 {
		return true
	}
	if len(trimmed) >= 8 && (strings.Contains(trimmed, "-") || strings.Contains(trimmed, "/") || strings.Contains(trimmed, ".")) {
		digits := 0
		for _, r := range trimmed {
			if r >= '0' && r <= '9' {
				digits++
			}
		}
		if digits >= 8 {
			return true
		}
	}
	return false
}

// normalizePesertaHeader memetakan ejaan header apa pun ke kunci kanonikal
// (nama_lengkap, nisn, cabang_lomba, dst.). Mengembalikan "" untuk kolom
// yang diabaikan seperti "No"/"Nomor".
func normalizePesertaHeader(h string) string {
	norm := strings.ToLower(h)
	norm = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, norm)

	alias := map[string]string{
		"nisn":                "nisn",
		"nonisn":              "nisn",
		"nis":                 "nisn",
		"nomorinduk":          "nisn",
		"nomorinduksiswa":     "nisn",
		"no":                  "",
		"nomor":               "",
		"urut":                "",

		"namalengkap":         "nama_lengkap",
		"nama":                "nama_lengkap",
		"namapeserta":         "nama_lengkap",
		"namaatlet":           "nama_lengkap",
		"peserta":             "nama_lengkap",
		"atlet":               "nama_lengkap",
		"siswa":               "nama_lengkap",

		"nik":                 "nik",
		"nomorindukpenduduk":  "nik",
		"nonik":               "nik",
		"nikpeserta":          "nik",
		"nikatlet":            "nik",
		"niksiswa":            "nik",
		"nikkependudukan":     "nik",

		"tanggallahir":        "tanggal_lahir",
		"tgllahir":            "tanggal_lahir",
		"tgl":                 "tanggal_lahir",
		"lahir":               "tanggal_lahir",
		"ttl":                 "tanggal_lahir",

		"jeniskelamin":        "jenis_kelamin",
		"jk":                  "jenis_kelamin",
		"kelamin":             "jenis_kelamin",
		"sex":                 "jenis_kelamin",
		"lakiperempuan":       "jenis_kelamin",

		"asalsekolah":         "asal_sekolah",
		"sekolah":             "asal_sekolah",
		"namasekolah":         "asal_sekolah",
		"instansi":            "asal_sekolah",

		"asalkabkota":         "asal_kabkota",
		"kabkota":             "asal_kabkota",
		"kabupaten":           "asal_kabkota",
		"kota":                "asal_kabkota",
		"asal":                "asal_kabkota",
		"asalkabupaten":       "asal_kabkota",
		"asalkab":             "asal_kabkota",
		"asalkabupatenkota":   "asal_kabkota",
		"kabupatenkota":       "asal_kabkota",
		"kabupatenkabupaten":  "asal_kabkota",
		"kabupatenasal":       "asal_kabkota",
		"kotakabupaten":       "asal_kabkota",
		"wilayah":             "asal_kabkota",
		"daerahasal":          "asal_kabkota",

		"cabanglomba":         "cabang_lomba",
		"cabang":              "cabang_lomba",
		"cabor":               "cabang_lomba",
		"cabangolahraga":      "cabang_lomba",
		"olahraga":            "cabang_lomba",
		"lomba":               "cabang_lomba",

		"pelatihnamalengkap":  "pelatih_nama_lengkap",
		"namapelatih":         "pelatih_nama_lengkap",
		"pelatih":             "pelatih_nama_lengkap",
		"pelatihnip":          "pelatih_nip_nuptk",
		"nip":                 "pelatih_nip_nuptk",
		"nuptk":               "pelatih_nip_nuptk",
		"nipnuptk":            "pelatih_nip_nuptk",
		"nippelatih":          "pelatih_nip_nuptk",
		"pelatihnohp":         "pelatih_no_hp",
		"nohp":                "pelatih_no_hp",
		"nohppelatih":         "pelatih_no_hp",
		"kontakpelatih":       "pelatih_no_hp",
		"nosertifikat":        "pelatih_no_sertifikat",
		"sertifikat":          "pelatih_no_sertifikat",
		"nosertifikatpendamping": "pelatih_no_sertifikat",
		"sertifikatpendamping": "pelatih_no_sertifikat",
		"nosripelatih":        "pelatih_no_sertifikat",
		"noskpelatih":         "pelatih_no_sertifikat",
		"nomorsertifikat":     "pelatih_no_sertifikat",
		"nosk":                "pelatih_no_sertifikat",
		"nokartupelatih":      "pelatih_no_sertifikat",
		"nosertifikatpelatih": "pelatih_no_sertifikat",
	}
	if canon, ok := alias[norm]; ok {
		return canon
	}
	// Fallback: pencocokan kata kunci supaya ejaan apa pun dikenali,
	// misalnya "No. NIP", "Nomor Induk Pegawai", "No. NUPTK", dll.
	// Urutan penting: periksa yang paling spesifik dulu.
	keywords := []struct {
		kw    string
		canon string
	}{
		{"nomorindukpegawai", "pelatih_nip_nuptk"},
		{"nuptk", "pelatih_nip_nuptk"},
		{"nip", "pelatih_nip_nuptk"},
		{"sertifikat", "pelatih_no_sertifikat"},
		{"pendamping", "pelatih_nama_lengkap"},
		{"nomorindukpenduduk", "nik"},
		{"ktp", "nik"},
		{"identitas", "nik"},
		{"nik", "nik"},
		{"nisn", "nisn"},
		{"nomorinduk", "nisn"},
		{"kabupaten", "asal_kabkota"},
		{"kabkota", "asal_kabkota"},
		{"kab", "asal_kabkota"},
		{"kota", "asal_kabkota"},
		{"sekolah", "asal_sekolah"},
		{"cabang", "cabang_lomba"},
		{"cabor", "cabang_lomba"},
		{"olahraga", "cabang_lomba"},
		{"tanggal", "tanggal_lahir"},
		{"lahir", "tanggal_lahir"},
		{"tgl", "tanggal_lahir"},
		{"kelamin", "jenis_kelamin"},
		{"hp", "pelatih_no_hp"},
		{"telp", "pelatih_no_hp"},
		{"telepon", "pelatih_no_hp"},
		{"kontak", "pelatih_no_hp"},
		{"pelatih", "pelatih_nama_lengkap"},
		{"nama", "nama_lengkap"},
	}
	for _, k := range keywords {
		if strings.Contains(norm, k.kw) {
			return k.canon
		}
	}
	return ""
}
