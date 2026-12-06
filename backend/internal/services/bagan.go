package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"o2sn-backend/internal/models"
)

// Status pertandingan (single-elimination).
const (
	StatusMenunggu    = "menunggu"
	StatusBye         = "bye"
	StatusBerlangsung = "berlangsung"
	StatusSelesai     = "selesai"
)

// statusKhususKalah — status khusus yang membuat peserta dianggap kalah/tidak
// lanjut sehingga lawannya otomatis menang (WO, DNS, DNF, DQ, RET, dan istilah
// khusus cabor).
var statusKhususKalah = map[string]bool{
	"WO": true, "DNS": true, "DNF": true, "DQ": true, "RET": true,
	"Kiken": true, "Hansoku": true, "Shikkaku": true,
}

var (
	ErrTidakAdaPeserta             = errors.New("tidak ada peserta VALID di cabang ini")
	ErrSatuPeserta                 = errors.New("hanya 1 peserta VALID — otomatis Juara 1 tanpa bagan")
	ErrSudahAdaPertandinganSelesai = errors.New("tidak bisa generate ulang: sudah ada pertandingan yang selesai")
)

// BaganTurnamenService — generate & memelihara bagan sistem gugur
// (single-elimination) beserta BYE otomatis.
type BaganTurnamenService struct {
	DB *mongo.Database
}

func NewBaganTurnamenService(db *mongo.Database) *BaganTurnamenService {
	return &BaganTurnamenService{DB: db}
}

// NamaBabak — memberi nama babak berdasarkan jumlah pertandingan di babak itu
// (pemetaan sama dengan frontend agar tampilan konsisten).
func NamaBabak(matchCount int) string {
	switch matchCount {
	case 1:
		return "Final"
	case 2:
		return "Semifinal"
	case 4:
		return "Perempat Final"
	case 8:
		return "16 Besar"
	case 16:
		return "32 Besar"
	case 32:
		return "64 Besar"
	default:
		return "Penyisihan"
	}
}

// NamaBabakSlot — nama babak berdasarkan jumlah SLOT (peserta yang bertanding)
// di babak itu, sesuai spesifikasi: nama babak = jumlah peserta YANG
// BERTANDING di babak tersebut. Format pangkat-2 penuh berarti babak dengan
// 64 slot bernama "64 Besar" (32 pertandingan), 32 slot → "32 Besar", dst.
func NamaBabakSlot(slots int) string {
	switch slots {
	case 2:
		return "Final"
	case 4:
		return "Semifinal"
	case 8:
		return "Perempat Final"
	case 16:
		return "16 Besar"
	case 32:
		return "32 Besar"
	case 64:
		return "64 Besar"
	default:
		if slots >= 8 {
			return fmt.Sprintf("%d Besar", slots)
		}
		return "Penyisihan"
	}
}

// SeedOrder — urutan benih (seed) standar "power of two bracket seeding":
// 1,2 lalu interleave c+1-s sampai seluruh slot terisi. Hasilnya unggulan
// tidak bertemu di awal DAN slot BYE (posisi seed n+1..P) tersebar
// berselang-seling di seluruh bagan (bukan menumpuk satu sisi).
func SeedOrder(power int) []int {
	order := []int{1, 2}
	for c := 4; c <= power; c *= 2 {
		next := make([]int, 0, len(order)*2)
		for _, s := range order {
			next = append(next, s, c+1-s)
		}
		order = next
	}
	return order
}

func nextPow2(n int) int {
	p := 1
	for p < n {
		p *= 2
	}
	return p
}

// GenerateResult — ringkasan hasil generate bagan.
type GenerateResult struct {
	CabangLombaID string   `json:"cabang_lomba_id"`
	JumlahPeserta int      `json:"jumlah_peserta"`
	JumlahSlot    int      `json:"jumlah_slot"`
	JumlahBye     int      `json:"jumlah_bye"`
	JumlahMatch   int      `json:"jumlah_match"`
	Babak         []string `json:"babak"`
}

// Generate — Bagian B: bangun bagan untuk cabang_lomba dengan FORMAT
// PANGKAT-2 PENUH (sesuai spesifikasi):
//
//  1. total_slot = 2^ceil(log2(n)) — jumlah slot SELALU pangkat-2
//     (36 peserta → 64 slot, 27 → 32, 32 → 32).
//  2. Babak ke-1 memiliki total_slot/2 pertandingan; SETIAP babak berikutnya
//     PERSIS setengah dari babak sebelumnya sampai tersisa 1 (Final):
//     [32, 16, 8, 4, 2, 1].
//  3. Nama babak = jumlah peserta YANG BERTANDING di babak itu (slot):
//     64 → "64 Besar", 32 → "32 Besar", 16 → "16 Besar", 8 → "Perempat
//     Final", 4 → "Semifinal", 2 → "Final". TIDAK ada "Penyisihan" buatan.
//  4. Slot kosong (total_slot − n) adalah BYE = 1 peserta yang LANGSUNG maju
//     tanpa bertanding (bukan kosong). SeedOrder menyebar peserta sehingga
//     BYE SELALU berpasangan dengan peserta asli — tidak ada pertandingan
//     kosong dan tidak ada peserta yang hilang.
//  5. Babak lanjutan dibuat kosong — terisi otomatis saat pemenang
//     ditentukan, termasuk BYE berantai untuk peserta tanpa calon lawan.
func (s *BaganTurnamenService) Generate(ctx context.Context, cabangID primitive.ObjectID, seedMode string) (*GenerateResult, error) {
	// 1. Peserta VALID.
	cursor, err := s.DB.Collection("peserta").Find(ctx, bson.M{
		"cabang_lomba_id":  cabangID,
		"status_verifikasi": "valid",
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []models.Peserta
	if err = cursor.All(ctx, &list); err != nil {
		return nil, err
	}
	switch len(list) {
	case 0:
		return nil, ErrTidakAdaPeserta
	case 1:
		return nil, ErrSatuPeserta
	}

	// Seeding: "acak" murni atau "abjad" (default, stabil).
	switch seedMode {
	case "acak":
		rand.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
	default:
		sort.Slice(list, func(i, j int) bool {
			return list[i].NamaLengkap < list[j].NamaLengkap
		})
	}

	n := len(list)

	// 2. Format pangkat-2: total slot & ukuran tiap babak (setengah persis).
	P := nextPow2(n) // total_slot = 2^ceil(log2 n)
	totalRounds := 0
	for size := P; size >= 2; size /= 2 {
		totalRounds++
	}
	sizes := make([]int, totalRounds) // [P/2, P/4, …, 1]
	for i := 0; i < totalRounds; i++ {
		sizes[i] = P >> uint(i+1)
	}

	// 3. Nama babak = jumlah slot/peserta yang bertanding di babak itu.
	babakNames := make([]string, totalRounds)
	for i := 0; i < totalRounds; i++ {
		babakNames[i] = NamaBabakSlot(P >> uint(i))
	}

	if _, err := s.DB.Collection("pertandingan").DeleteMany(ctx, bson.M{"cabang_lomba_id": cabangID}); err != nil {
		return nil, err
	}

	now := time.Now()
	var docs []interface{}

	// 4. Babak pertama: pasangkan sesuai SeedOrder (urutan benih pangkat-2).
	//    Slot yang tidak terisi peserta asli = BYE (peserta lawan langsung
	//    maju). Distribusi SeedOrder menjamin setiap pertandingan babak
	//    pertama memiliki minimal 1 peserta asli (BYE < setengah slot).
	order := SeedOrder(P)
	for i := 0; i < sizes[0]; i++ {
		s1, s2 := order[2*i], order[2*i+1]
		var p1, p2 *models.Peserta
		if s1 <= n {
			p1 = &list[s1-1]
		}
		if s2 <= n {
			p2 = &list[s2-1]
		}
		m := models.Pertandingan{
			CabangLombaID: cabangID,
			Babak:         babakNames[0],
			NomorBagan:    i + 1,
			Status:        StatusMenunggu,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		switch {
		case p1 != nil && p2 != nil:
			id1, id2 := p1.ID, p2.ID
			m.Peserta1ID = &id1
			m.Peserta2ID = &id2
		case p1 != nil:
			id1 := p1.ID
			m.Peserta1ID = &id1
			m.PemenangID = &id1
			m.Status = StatusBye
			m.RiwayatBye = []models.RiwayatBye{{
				PesertaID: id1,
				Babak:     babakNames[0],
				Alasan:    fmt.Sprintf("BYE babak pertama (format pangkat-2: %d slot, %d peserta)", P, n),
				Pada:      now,
			}}
		case p2 != nil:
			id2 := p2.ID
			m.Peserta2ID = &id2
			m.PemenangID = &id2
			m.Status = StatusBye
			m.RiwayatBye = []models.RiwayatBye{{
				PesertaID: id2,
				Babak:     babakNames[0],
				Alasan:    fmt.Sprintf("BYE babak pertama (format pangkat-2: %d slot, %d peserta)", P, n),
				Pada:      now,
			}}
		default:
			// Tidak mungkin dengan distribusi SeedOrder (jumlah BYE < slot/2).
			return nil, fmt.Errorf("format bagan tidak konsisten: pertandingan tanpa peserta di babak %s", babakNames[0])
		}
		docs = append(docs, m)
	}

	// 5. Babak berikutnya dibuat KOSONG (menunggu diisi pemenang). Jumlah
	//    pertandingan = PERSIS setengah dari babak sebelumnya.
	for roundIdx := 1; roundIdx < totalRounds; roundIdx++ {
		size := sizes[roundIdx]
		babak := babakNames[roundIdx]
		for i := 0; i < size; i++ {
			docs = append(docs, models.Pertandingan{
				CabangLombaID: cabangID,
				Babak:         babak,
				NomorBagan:    i + 1,
				Status:        StatusMenunggu,
				CreatedAt:     now,
				UpdatedAt:     now,
			})
		}
	}

	if _, err := s.DB.Collection("pertandingan").InsertMany(ctx, docs); err != nil {
		return nil, err
	}

	// Propagasi pemenang BYE babak pertama ke babak-babak yang sudah pasti,
	// memastikan slot-slot yang terisi pemenang BYE langsung lanjut.
	if err := s.ResolusiLengkap(ctx, cabangID); err != nil {
		return nil, err
	}

	// 6. Validasi integritas bagan (Bagian B): format pangkat-2, tiap babak
	//    setengah, nol peserta hilang.
	if err := s.ValidasiBagan(ctx, cabangID); err != nil {
		return nil, err
	}

	return &GenerateResult{
		CabangLombaID: cabangID.Hex(),
		JumlahPeserta: n,
		JumlahSlot:    P,
		JumlahBye:     P - n,
		JumlahMatch:   sizes[0],
		Babak:         babakNames,
	}, nil
}

// urutanBabak — urutan nama babak dari paling banyak pertandingan (babak
// pertama) ke paling sedikit (Final), untuk memetakan nomor_bagan antar babak.
func (s *BaganTurnamenService) UrutanBabak(ctx context.Context, cabangID primitive.ObjectID) ([]string, error) {
	cur, err := s.DB.Collection("pertandingan").Find(ctx,
		bson.M{"cabang_lomba_id": cabangID},
		options.Find().SetProjection(bson.M{"babak": 1, "nomor_bagan": 1}),
	)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	type row struct {
		Babak      string `bson:"babak"`
		NomorBagan int    `bson:"nomor_bagan"`
	}
	var rows []row
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}

	perBabak := map[string]int{}
	for _, r := range rows {
		if r.NomorBagan > perBabak[r.Babak] {
			perBabak[r.Babak] = r.NomorBagan
		}
	}
	names := make([]string, 0, len(perBabak))
	for name := range perBabak {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		return perBabak[names[i]] > perBabak[names[j]]
	})
	return names, nil
}

// ProsesPemenang — Bagian C: setiap pertandingan yang mendapat pemenang_id
// (dari input juri maupun otomatis dari BYE) otomatis memajukan pemenangnya ke
// babak berikutnya.
//
//	Pemetaan: pertandingan ke-n dan ke-n+1 di babak sekarang → slot A dan B
//	dari pertandingan ke-ceil(n/2) di babak berikutnya. (n ganjil = slot A.)
func (s *BaganTurnamenService) ProsesPemenang(ctx context.Context, matchID primitive.ObjectID) error {
	var m models.Pertandingan
	if err := s.DB.Collection("pertandingan").FindOne(ctx, bson.M{"_id": matchID}).Decode(&m); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil
		}
		return err
	}
	if m.PemenangID == nil {
		return nil
	}

	names, err := s.UrutanBabak(ctx, m.CabangLombaID)
	if err != nil {
		return err
	}
	idx := -1
	for i, name := range names {
		if name == m.Babak {
			idx = i
			break
		}
	}
	if idx == -1 || idx+1 >= len(names) {
		return nil // di Final → tidak ada babak berikutnya
	}
	nextBabak := names[idx+1]
	targetIdx := int(math.Ceil(float64(m.NomorBagan) / 2))

	var target models.Pertandingan
	if err := s.DB.Collection("pertandingan").FindOne(ctx, bson.M{
		"cabang_lomba_id": m.CabangLombaID,
		"babak":           nextBabak,
		"nomor_bagan":     targetIdx,
	}).Decode(&target); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil
		}
		return err
	}

	slotA := m.NomorBagan%2 == 1
	update := bson.M{"updated_at": time.Now()}
	if slotA && target.Peserta1ID == nil {
		update["peserta1_id"] = m.PemenangID
	} else if !slotA && target.Peserta2ID == nil {
		update["peserta2_id"] = m.PemenangID
	} else {
		// Slot sudah terisi — pemenang lain lebih dahulu. Pertahankan status
		// babak tujuan (mungkin masih menunggu slot satunya).
		return nil
	}
	if target.Peserta1ID != nil || target.Peserta2ID != nil {
		update["status"] = StatusBerlangsung
	}
	if _, err := s.DB.Collection("pertandingan").UpdateOne(ctx, bson.M{"_id": target.ID}, bson.M{"$set": update}); err != nil {
		return err
	}

	return s.ProsesByeBerantai(ctx, m.CabangLombaID, nextBabak, idx+1)
}

// GantiPemenangLanjut — koreksi juri: pemenang lama sudah terpasang di slot
// babak berikutnya. Ganti slot itu dengan pemenang baru (bila lama masih
// menempati slot) agar hasil koreksi menyebar ke bawah.
func (s *BaganTurnamenService) GantiPemenangLanjut(ctx context.Context, matchID primitive.ObjectID, pemenangLama, pemenangBaru *primitive.ObjectID) error {
	var m models.Pertandingan
	if err := s.DB.Collection("pertandingan").FindOne(ctx, bson.M{"_id": matchID}).Decode(&m); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil
		}
		return err
	}
	if pemenangLama == nil || pemenangBaru == nil || *pemenangLama == *pemenangBaru {
		return nil
	}

	names, err := s.UrutanBabak(ctx, m.CabangLombaID)
	if err != nil {
		return err
	}
	idx := -1
	for i, name := range names {
		if name == m.Babak {
			idx = i
			break
		}
	}
	if idx == -1 || idx+1 >= len(names) {
		return nil // di Final → tidak ada babak berikutnya
	}
	nextBabak := names[idx+1]
	targetIdx := int(math.Ceil(float64(m.NomorBagan) / 2))

	var target models.Pertandingan
	if err := s.DB.Collection("pertandingan").FindOne(ctx, bson.M{
		"cabang_lomba_id": m.CabangLombaID,
		"babak":           nextBabak,
		"nomor_bagan":     targetIdx,
	}).Decode(&target); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil
		}
		return err
	}

	update := bson.M{"updated_at": time.Now()}
	changed := false
	if target.Peserta1ID != nil && *target.Peserta1ID == *pemenangLama {
		update["peserta1_id"] = pemenangBaru
		changed = true
	} else if target.Peserta2ID != nil && *target.Peserta2ID == *pemenangLama {
		update["peserta2_id"] = pemenangBaru
		changed = true
	} else if target.Peserta1ID == nil && m.NomorBagan%2 == 1 {
		update["peserta1_id"] = pemenangBaru
		changed = true
	} else if target.Peserta2ID == nil && m.NomorBagan%2 == 0 {
		update["peserta2_id"] = pemenangBaru
		changed = true
	}
	if !changed {
		return nil
	}
	if target.Peserta1ID != nil || target.Peserta2ID != nil {
		update["status"] = StatusBerlangsung
	}
	if _, err := s.DB.Collection("pertandingan").UpdateOne(ctx, bson.M{"_id": target.ID}, bson.M{"$set": update}); err != nil {
		return err
	}
	return s.ProsesByeBerantai(ctx, m.CabangLombaID, nextBabak, idx+1)
}

// ProsesByeBerantai — Bagian C.3: setelah target babak diisi, perbaiki slot
// yang hanya berisi satu peserta dan yang lawannya sudah dipastikan (BYE/
// selesai) tapi belum dipakai — isi ulang; jika tetap tanpa lawan sampai tuntas,
// tandai "bye" + catat RiwayatBye untuk audit panitia.
func (b *BaganTurnamenService) ProsesByeBerantai(ctx context.Context, cabangID primitive.ObjectID, babak string, idx int) error {
	names, err := b.UrutanBabak(ctx, cabangID)
	if err != nil {
		return err
	}
	if idx-1 < 0 || idx >= len(names) {
		return nil
	}
	prevBabak := names[idx-1]

	cur, err := b.DB.Collection("pertandingan").Find(ctx, bson.M{
		"cabang_lomba_id": cabangID,
		"babak":           babak,
	})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	var matches []models.Pertandingan
	if err := cur.All(ctx, &matches); err != nil {
		return err
	}

	now := time.Now()
	for _, m := range matches {
		if m.Status == StatusSelesai || m.PemenangID != nil {
			continue
		}
		// Tentukan slot kosong & sumber pasangannya.
		var sumberNomor int
		var slotTujuan string
		switch {
		case m.Peserta1ID == nil && m.Peserta2ID != nil:
			sumberNomor = m.NomorBagan*2 - 1
			slotTujuan = "peserta1_id"
		case m.Peserta2ID == nil && m.Peserta1ID != nil:
			sumberNomor = m.NomorBagan * 2
			slotTujuan = "peserta2_id"
		default:
			continue
		}

		var sumber models.Pertandingan
		err := b.DB.Collection("pertandingan").FindOne(ctx, bson.M{
			"cabang_lomba_id": cabangID,
			"babak":           prevBabak,
			"nomor_bagan":     sumberNomor,
		}).Decode(&sumber)

		switch {
		case errors.Is(err, mongo.ErrNoDocuments):
			// Tidak ada pertandingan sumber di babak sebelumnya (babak
			// sebelumnya lebih pendek dari 2× jumlah pertandingan babak ini)
			// → lawan TIDAK akan pernah ada → BYE berantai di bawah.
		case err != nil:
			continue
		case sumber.PemenangID == nil:
			continue // lawan belum ditentukan → normal "menunggu"
		case (sumberNomor%2 == 1 && sumber.Peserta1ID == nil) ||
			(sumberNomor%2 == 0 && sumber.Peserta2ID == nil):
			continue // sumber belum memakai slotnya → tunggu
		default:
			// Sumber sudah jelas & slotnya terpakai → isi slot kosong sekarang.
			if _, err := b.DB.Collection("pertandingan").UpdateOne(ctx, bson.M{"_id": m.ID},
				bson.M{"$set": bson.M{slotTujuan: sumber.PemenangID, "updated_at": now}}); err != nil {
				return err
			}
			if _, err := b.DB.Collection("pertandingan").UpdateOne(ctx, bson.M{"_id": m.ID},
				bson.M{"$set": bson.M{"status": StatusBerlangsung, "updated_at": now}}); err != nil {
				return err
			}
			continue
		}

		// BYE berantai: peserta tunggal tanpa calon lawan → lanjut otomatis.
		next := m.Peserta1ID
		if next == nil {
			next = m.Peserta2ID
		}
		if next == nil {
			continue
		}
		riwayat := append(m.RiwayatBye, models.RiwayatBye{
			PesertaID: *next,
			Babak:     babak,
			Alasan:    "BYE berantai: tidak ada lawan tersisa di " + prevBabak + " (jumlah peserta ganjil)",
			Pada:      now,
		})
		if _, err := b.DB.Collection("pertandingan").UpdateOne(ctx, bson.M{"_id": m.ID},
			bson.M{"$set": bson.M{
				"status":      StatusBye,
				"pemenang_id": next,
				"riwayat_bye": riwayat,
				"updated_at":  now,
			}}); err != nil {
			return err
		}
		// Majukan otomatis ke babak berikutnya (Rekursif lewat ProsesPemenang).
		_ = b.ProsesPemenang(ctx, m.ID)
	}
	return nil
}

// ResolusiLengkap — propagasi semua pemenang BYE/langsung dari depan ke
// belakang sampai bagan penuh (dipanggil setelah generate, dan aman dipanggil
// kapan pun karena hanya mengisi slot kosong).
func (b *BaganTurnamenService) ResolusiLengkap(ctx context.Context, cabangID primitive.ObjectID) error {
	names, err := b.UrutanBabak(ctx, cabangID)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return nil
	}
	// Load seluruh pertandingan.
	cur, err := b.DB.Collection("pertandingan").Find(ctx, bson.M{"cabang_lomba_id": cabangID})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	var all []models.Pertandingan
	if err := cur.All(ctx, &all); err != nil {
		return err
	}

	// Pemetakan per namaBabak: (nomorBagan) → match
	byRound := map[string]map[int]models.Pertandingan{}
	for _, m := range all {
		if byRound[m.Babak] == nil {
			byRound[m.Babak] = map[int]models.Pertandingan{}
		}
		byRound[m.Babak][m.NomorBagan] = m
	}

	// Untuk setiap babak dari awal ke akhir: propagasi pemenang berstatus
	// selesai/bye dari babak ini ke babak berikutnya (hanya slot kosong).
	for i := 0; i+1 < len(names); i++ {
		round := byRound[names[i]]
		nextRound := byRound[names[i+1]]
		if round == nil || nextRound == nil {
			continue
		}
		for n, m := range round {
			if m.PemenangID == nil {
				continue
			}
			targetIdx := int(math.Ceil(float64(n) / 2))
			t, ok := nextRound[targetIdx]
			if !ok {
				continue
			}
			slotA := n%2 == 1
			update := map[string]interface{}{"updated_at": time.Now()}
			filled := false
			if slotA && t.Peserta1ID == nil {
				update["peserta1_id"] = m.PemenangID
				filled = true
			} else if !slotA && t.Peserta2ID == nil {
				update["peserta2_id"] = m.PemenangID
				filled = true
			}
			if !filled {
				continue
			}
			// Setelah slot terisi, cek apakah babak tujuan kini penuh (slot
			// pasangannya sudah terisi lebih dulu).
			if t.Peserta1ID != nil || t.Peserta2ID != nil {
				update["status"] = StatusBerlangsung
			}
			if _, err := b.DB.Collection("pertandingan").UpdateOne(ctx, bson.M{"_id": t.ID}, bson.M{"$set": update}); err != nil {
				return err
			}
			nextRound[targetIdx] = applyUpdate(t, update)
		}
	}

	// BYE berantai: babak yang lebih pendek dari 2× babak sebelumnya (jumlah
	// peserta ganjil) membuat peserta tanpa calon lawan lanjut otomatis.
	// Diproses dari babak awal ke akhir; setiap BYE berantai memajukan
	// pemenangnya (dan bisa memicu BYE lagi di babak berikutnya).
	for i := 1; i < len(names); i++ {
		if err := b.ProsesByeBerantai(ctx, cabangID, names[i], i); err != nil {
			return err
		}
	}
	return nil
}

// ValidasiBagan — Bagian B: memverifikasi integritas bagan turnamen.
// Dipanggil setelah generate dan setelah advance pemenang (handler).
// Pemeriksaan (toleran terhadap pertandingan yang belum selesai):
//
//  1. Babak pertama: jumlah pertandingan = pangkat-2 dan tidak ada
//     pertandingan kosong (setiap match punya minimal 1 peserta asli/BYE).
//  2. Setiap babak berikutnya PERSIS setengah dari babak sebelumnya
//     (32 → 16 → 8 → 4 → 2 → 1).
//  3. Nol peserta hilang: setiap pemenang babak sebelumnya terisi di babak
//     berikutnya, dan setiap peserta babak berikutnya berasal dari pemenang
//     babak sebelumnya (tidak ada yang muncul/menghilang).
func (b *BaganTurnamenService) ValidasiBagan(ctx context.Context, cabangID primitive.ObjectID) error {
	names, err := b.UrutanBabak(ctx, cabangID)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return nil
	}

	cur, err := b.DB.Collection("pertandingan").Find(ctx, bson.M{"cabang_lomba_id": cabangID})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	var all []models.Pertandingan
	if err := cur.All(ctx, &all); err != nil {
		return err
	}

	byRound := map[string][]models.Pertandingan{}
	for _, m := range all {
		byRound[m.Babak] = append(byRound[m.Babak], m)
	}

	gagal := func(format string, args ...interface{}) error {
		return fmt.Errorf("validasi bagan gagal: "+format, args...)
	}

	// 1. Babak pertama: pangkat-2 & tidak ada pertandingan kosong.
	first := byRound[names[0]]
	if len(first) < 1 || len(first)&(len(first)-1) != 0 {
		return gagal("babak pertama %q memiliki %d pertandingan (bukan pangkat-2)", names[0], len(first))
	}
	for _, m := range first {
		if m.Peserta1ID == nil && m.Peserta2ID == nil {
			return gagal("pertandingan %q #%d kosong (tanpa peserta/BYE)", names[0], m.NomorBagan)
		}
	}

	// 2. Setiap babak berikutnya = PERSIS setengah babak sebelumnya.
	prevCount := len(first)
	for i := 1; i < len(names); i++ {
		curCount := len(byRound[names[i]])
		if curCount != prevCount/2 {
			return gagal("babak %q memiliki %d pertandingan, seharusnya setengah dari %q (%d)", names[i], curCount, names[i-1], prevCount/2)
		}
		prevCount = curCount
	}

	// 3. Nol peserta hilang: pemenang babak ini ⟺ peserta babak berikutnya.
	for i := 0; i+1 < len(names); i++ {
		pemenang := map[primitive.ObjectID]bool{}
		for _, m := range byRound[names[i]] {
			if m.PemenangID != nil {
				pemenang[*m.PemenangID] = true
			}
		}
		pesertaNext := map[primitive.ObjectID]bool{}
		for _, m := range byRound[names[i+1]] {
			if m.Peserta1ID != nil {
				pesertaNext[*m.Peserta1ID] = true
			}
			if m.Peserta2ID != nil {
				pesertaNext[*m.Peserta2ID] = true
			}
		}
		for pid := range pemenang {
			if !pesertaNext[pid] {
				return gagal("pemenang %s di babak %q tidak terisi di babak %q", pid.Hex(), names[i], names[i+1])
			}
		}
		for pid := range pesertaNext {
			if !pemenang[pid] {
				return gagal("peserta %s di babak %q tidak berasal dari pemenang babak %q", pid.Hex(), names[i+1], names[i])
			}
		}
	}
	return nil
}

func applyUpdate(m models.Pertandingan, u map[string]interface{}) models.Pertandingan {
	if v, ok := u["peserta1_id"]; ok {
		if id, ok := v.(*primitive.ObjectID); ok {
			m.Peserta1ID = id
		}
	}
	if v, ok := u["peserta2_id"]; ok {
		if id, ok := v.(*primitive.ObjectID); ok {
			m.Peserta2ID = id
		}
	}
	return m
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// StatusKalah — apakah status khusus ini membuat peserta kalah.
func IsStatusKhususKalah(s string) bool {
	return statusKhususKalah[s]
}

// SwapBye — menukar peserta yang mendapat BYE di suatu pertandingan.
// matchID = pertandingan BYE saat ini, newByeID = peserta yang akan di-BYE
// (saat ini di pertandingan normal). Peserta lama di BYE dipindah ke
// pertandingan normal menggantikan newByeID.
//
// Syarat: match harus status "bye", babak belum ada yang "selesai",
// dan newByeID harus berada di pertandingan lain pada babak yang sama.
func (s *BaganTurnamenService) SwapBye(ctx context.Context, matchID, newByeID primitive.ObjectID) error {
	// 1. Ambil pertandingan BYE saat ini.
	var byeMatch models.Pertandingan
	if err := s.DB.Collection("pertandingan").FindOne(ctx, bson.M{
		"_id":    matchID,
		"status": StatusBye,
	}).Decode(&byeMatch); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return errors.New("pertandingan BYE tidak ditemukan atau bukan berstatus BYE")
		}
		return err
	}

	// 2. Guard: babak ini belum ada yang selesai.
	selesai, err := s.DB.Collection("pertandingan").CountDocuments(ctx, bson.M{
		"cabang_lomba_id": byeMatch.CabangLombaID,
		"babak":           byeMatch.Babak,
		"status":          StatusSelesai,
	})
	if err != nil {
		return err
	}
	if selesai > 0 {
		return errors.New("tidak bisa ubah BYE: sudah ada pertandingan selesai di babak ini")
	}

	// 3. Peserta lama yang saat ini BYE.
	oldByeID := byeMatch.Peserta1ID
	if oldByeID == nil {
		oldByeID = byeMatch.Peserta2ID
	}
	if oldByeID == nil {
		return errors.New("pertandingan BYE tidak memiliki peserta")
	}

	// Jika peserta yang dipilih sama dengan yang sudah BYE, tidak perlu apa-apa.
	if *oldByeID == newByeID {
		return nil
	}

	// 4. Cari pertandingan normal tempat newByeID berada (babak sama).
	var normalMatch models.Pertandingan
	err = s.DB.Collection("pertandingan").FindOne(ctx, bson.M{
		"cabang_lomba_id": byeMatch.CabangLombaID,
		"babak":           byeMatch.Babak,
		"status":          bson.M{"$in": []string{StatusMenunggu, StatusBerlangsung}},
		"$or": []bson.M{
			{"peserta1_id": newByeID},
			{"peserta2_id": newByeID},
		},
	}).Decode(&normalMatch)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return errors.New("peserta yang dipilih tidak ditemukan di pertandingan manapun pada babak ini")
		}
		return err
	}

	now := time.Now()

	// 5. Di pertandingan normal, ganti newByeID → oldByeID (peserta lama masuk).
	normalUpdate := bson.M{"updated_at": now}
	if normalMatch.Peserta1ID != nil && *normalMatch.Peserta1ID == newByeID {
		normalUpdate["peserta1_id"] = oldByeID
	} else if normalMatch.Peserta2ID != nil && *normalMatch.Peserta2ID == newByeID {
		normalUpdate["peserta2_id"] = oldByeID
	}
	if _, err := s.DB.Collection("pertandingan").UpdateOne(ctx,
		bson.M{"_id": normalMatch.ID},
		bson.M{"$set": normalUpdate},
	); err != nil {
		return err
	}

	// 6. Di pertandingan BYE, ganti oldByeID → newByeID.
	byeUpdate := bson.M{
		"peserta1_id": &newByeID,
		"peserta2_id": nil,
		"pemenang_id": &newByeID,
		"status":      StatusBye,
		"riwayat_bye": []models.RiwayatBye{{
			PesertaID: newByeID,
			Babak:     byeMatch.Babak,
			Alasan:    "BYE manual dipilih oleh panitia (swap)",
			Pada:      now,
		}},
		"updated_at": now,
	}
	if _, err := s.DB.Collection("pertandingan").UpdateOne(ctx,
		bson.M{"_id": byeMatch.ID},
		bson.M{"$set": byeUpdate},
	); err != nil {
		return err
	}

	// 7. Bersihkan slot babak berikutnya yang terisi oleh pemenang BYE lama,
	//    lalu isi ulang dengan pemenang BYE baru + propagasi berantai.
	names, err := s.UrutanBabak(ctx, byeMatch.CabangLombaID)
	if err != nil {
		return err
	}
	curIdx := -1
	for i, n := range names {
		if n == byeMatch.Babak {
			curIdx = i
			break
		}
	}
	if curIdx >= 0 && curIdx+1 < len(names) {
		nextBabak := names[curIdx+1]
		targetIdx := int(math.Ceil(float64(byeMatch.NomorBagan) / 2))
		slotA := byeMatch.NomorBagan%2 == 1

		// Bersihkan slot lama di babak berikutnya.
		clearField := "peserta2_id"
		if slotA {
			clearField = "peserta1_id"
		}
		clearUpdate := bson.M{clearField: nil, "updated_at": now}

		// Cek apakah pertandingan tujuan juga BYE dan harus direset.
		var nextMatch models.Pertandingan
		if err := s.DB.Collection("pertandingan").FindOne(ctx, bson.M{
			"cabang_lomba_id": byeMatch.CabangLombaID,
			"babak":           nextBabak,
			"nomor_bagan":     targetIdx,
		}).Decode(&nextMatch); err == nil {
			// Reset jika pertandingan tujuan belum selesai.
			if nextMatch.Status != StatusSelesai {
				// Jika pertandingan tujuan juga BYE karena pemenang lama, reset statusnya.
				if nextMatch.Status == StatusBye && nextMatch.PemenangID != nil && *nextMatch.PemenangID == *oldByeID {
					clearUpdate["status"] = StatusMenunggu
					clearUpdate["pemenang_id"] = nil
					clearUpdate["riwayat_bye"] = nil
				}
				if _, err := s.DB.Collection("pertandingan").UpdateOne(ctx,
					bson.M{"_id": nextMatch.ID},
					bson.M{"$set": clearUpdate},
				); err != nil {
					return err
				}
			}
		}
	}

	// 8. Re-resolve seluruh bagan (aman dipanggil kapan pun).
	return s.ResolusiLengkap(ctx, byeMatch.CabangLombaID)
}