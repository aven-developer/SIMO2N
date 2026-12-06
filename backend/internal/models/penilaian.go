package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AspekPenilaian — aspek penilaian parametrik per cabang olahraga.
// Collection: aspek_penilaian.
type AspekPenilaian struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CabangLombaID primitive.ObjectID `bson:"cabang_lomba_id" json:"cabang_lomba_id"`
	NamaAspek     string             `bson:"nama_aspek" json:"nama_aspek"`
	Indikator     string             `bson:"indikator" json:"indikator"`
	BobotPersen   float64            `bson:"bobot_persen" json:"bobot_persen"`
	TipeInput     string             `bson:"tipe_input" json:"tipe_input"` // waktu, angka, status_dropdown, nilai_elemen
	OpsiDropdown  []string           `bson:"opsi_dropdown,omitempty" json:"opsi_dropdown,omitempty"`
	Kategori      string             `bson:"kategori,omitempty" json:"kategori,omitempty"` // speed, lead (Panjat Tebing)
	Urutan        int                `bson:"urutan" json:"urutan"`
}

// NilaiAspek — satu item nilai per aspek dalam penilaian.
type NilaiAspek struct {
	AspekID   primitive.ObjectID `bson:"aspek_id" json:"aspek_id"`
	NamaAspek string             `bson:"nama_aspek" json:"nama_aspek"`
	NilaiRaw  interface{}        `bson:"nilai_raw" json:"nilai_raw"`   // bisa string (waktu), float64 (angka), string (dropdown)
	NilaiNum  float64            `bson:"nilai_num" json:"nilai_num"`   // nilai numerik setelah konversi
	Bobot     float64            `bson:"bobot" json:"bobot"`           // bobot_persen saat penilaian
}

// Penilaian — nilai yang diinputkan juri untuk peserta.
// Collection: penilaian.
type Penilaian struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PesertaID     primitive.ObjectID `bson:"peserta_id" json:"peserta_id"`
	JuriID        primitive.ObjectID `bson:"juri_id" json:"juri_id"`
	CabangLombaID primitive.ObjectID `bson:"cabang_lomba_id" json:"cabang_lomba_id"`
	Babak         string             `bson:"babak" json:"babak"` // Penyisihan, Perempat Final, Semifinal, Final, dll
	NilaiPerAspek []NilaiAspek       `bson:"nilai_per_aspek" json:"nilai_per_aspek"`
	TotalNilai    float64            `bson:"total_nilai" json:"total_nilai"`
	Bonus         float64            `bson:"bonus,omitempty" json:"bonus,omitempty"`         // Senam: bonus elemen
	StatusKhusus  string             `bson:"status_khusus,omitempty" json:"status_khusus,omitempty"` // DNS, DNF, WO, DQ, RET
	CatatanTieBreak string           `bson:"catatan_tie_break,omitempty" json:"catatan_tie_break,omitempty"`
	Catatan       string             `bson:"catatan,omitempty" json:"catatan,omitempty"`
	DinilaiPada   time.Time          `bson:"dinilai_pada" json:"dinilai_pada"`
	CreatedAt     time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at" json:"updated_at"`
}

// Juara — penetapan juara resmi oleh admin/panitia.
// Collection: juara.
type Juara struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CabangLombaID  primitive.ObjectID `bson:"cabang_lomba_id" json:"cabang_lomba_id"`
	Juara1         primitive.ObjectID `bson:"juara_1,omitempty" json:"juara_1,omitempty"`
	Juara2         primitive.ObjectID `bson:"juara_2,omitempty" json:"juara_2,omitempty"`
	Juara3         primitive.ObjectID `bson:"juara_3,omitempty" json:"juara_3,omitempty"`
	Harapan1       primitive.ObjectID `bson:"harapan_1,omitempty" json:"harapan_1,omitempty"`
	Harapan2       primitive.ObjectID `bson:"harapan_2,omitempty" json:"harapan_2,omitempty"`
	Harapan3       primitive.ObjectID `bson:"harapan_3,omitempty" json:"harapan_3,omitempty"`
	DitetapkanOleh primitive.ObjectID `bson:"ditetapkan_oleh" json:"ditetapkan_oleh"`
	DitetapkanPada time.Time          `bson:"ditetapkan_pada" json:"ditetapkan_pada"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
}

// BaganPertandingan — untuk cabor bagan gugur (Bulu Tangkis).
// Collection: bagan_pertandingan.
type BaganPertandingan struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CabangLombaID primitive.ObjectID `bson:"cabang_lomba_id" json:"cabang_lomba_id"`
	Babak         string             `bson:"babak" json:"babak"`           // final, semifinal, quarterfinal, dst
	NomorMatch    int                `bson:"nomor_match" json:"nomor_match"`
	Peserta1ID    primitive.ObjectID `bson:"peserta_1_id,omitempty" json:"peserta_1_id,omitempty"`
	Peserta2ID    primitive.ObjectID `bson:"peserta_2_id,omitempty" json:"peserta_2_id,omitempty"`
	SkorGame1P1   int                `bson:"skor_game1_p1" json:"skor_game1_p1"`
	SkorGame1P2   int                `bson:"skor_game1_p2" json:"skor_game1_p2"`
	SkorGame2P1   int                `bson:"skor_game2_p1" json:"skor_game2_p1"`
	SkorGame2P2   int                `bson:"skor_game2_p2" json:"skor_game2_p2"`
	SkorGame3P1   int                `bson:"skor_game3_p1" json:"skor_game3_p1"`
	SkorGame3P2   int                `bson:"skor_game3_p2" json:"skor_game3_p2"`
	PemenangID    primitive.ObjectID `bson:"pemenang_id,omitempty" json:"pemenang_id,omitempty"`
	Status        string             `bson:"status" json:"status"` // pending, selesai, wo, ret, dq
	CreatedAt     time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at" json:"updated_at"`
}
