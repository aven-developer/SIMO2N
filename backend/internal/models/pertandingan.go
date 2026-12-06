package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RiwayatBye — catatan audit mengapa sebuah pertandingan berstatus "bye"
// (tidak bertanding karena kekurangan lawan). Diisi otomatis oleh
// BaganTurnamenService untuk kasus BYE langsung maupun BYE berantai.
type RiwayatBye struct {
	PesertaID primitive.ObjectID `bson:"peserta_id" json:"peserta_id"`
	Babak     string             `bson:"babak" json:"babak"`
	Alasan    string             `bson:"alasan" json:"alasan"`
	Pada      time.Time          `bson:"pada" json:"pada"`
}

// LogPerubahan — catatan perubahan manual (mis. override pasangan oleh
// panitia saat reschedule/WO). Collection: pertandingan.
type LogPerubahan struct {
	Oleh      primitive.ObjectID `bson:"oleh,omitempty" json:"oleh,omitempty"`
	Keterangan string            `bson:"keterangan" json:"keterangan"`
	Pada      time.Time          `bson:"pada" json:"pada"`
}

// Pertandingan — dokumen bagan turnamen sistem gugur (single-elimination).
// Collection: pertandingan.
//
// Mapping ke spesifikasi:
//   - babak          → contoh "16 Besar", "Perempat Final", "Semifinal", "Final"
//   - nomor_bagan    → posisi slot di bagan (urutan render visual),
//                      pertandingan ke-n dan ke-n+1 di babak sekarang mengisi
//                      slot A dan B pertandingan ke-ceil(n/2) di babak berikutnya
//   - peserta1_id / peserta2_id → peserta A dan B; null berarti BYE untuk peserta lainnya
//   - status         → "menunggu" | "bye" | "berlangsung" | "selesai"
//   - pemenang_id    → otomatis diisi peserta yang tersisa bila status = "bye"
//   - hasil_penilaian → detail skor per cabor (Game 1/2/3 bulu tangkis, poin
//                      per aspek pencak silat, dst)
//   - dinilai_oleh / dinilai_pada → siapa & kapan pertandingan diselesaikan
type Pertandingan struct {
	ID            primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	CabangLombaID primitive.ObjectID  `bson:"cabang_lomba_id" json:"cabang_lomba_id"`
	Babak         string              `bson:"babak" json:"babak"`
	NomorMatch    int                 `bson:"nomor_match,omitempty" json:"nomor_match,omitempty"` // legacy (manual override)
	NomorBagan    int                 `bson:"nomor_bagan" json:"nomor_bagan"`
	Peserta1ID    *primitive.ObjectID `bson:"peserta1_id,omitempty" json:"peserta1_id,omitempty"`
	Peserta2ID    *primitive.ObjectID `bson:"peserta2_id,omitempty" json:"peserta2_id,omitempty"`
	PemenangID    *primitive.ObjectID `bson:"pemenang_id,omitempty" json:"pemenang_id,omitempty"`
	Status        string              `bson:"status" json:"status"` // menunggu | bye | berlangsung | selesai
	HasilPenilaian bson.M             `bson:"hasil_penilaian,omitempty" json:"hasil_penilaian,omitempty"`
	DinilaiOleh   *primitive.ObjectID `bson:"dinilai_oleh,omitempty" json:"dinilai_oleh,omitempty"`
	DinilaiPada   *time.Time          `bson:"dinilai_pada,omitempty" json:"dinilai_pada,omitempty"`
	RiwayatBye    []RiwayatBye        `bson:"riwayat_bye,omitempty" json:"riwayat_bye,omitempty"`
	LogPerubahan  []LogPerubahan      `bson:"log_perubahan,omitempty" json:"log_perubahan,omitempty"`
	CreatedAt     time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time           `bson:"updated_at" json:"updated_at"`

	// Relasi untuk JSON
	Peserta1 *Peserta `bson:"-" json:"peserta1,omitempty"`
	Peserta2 *Peserta `bson:"-" json:"peserta2,omitempty"`
	Pemenang *Peserta `bson:"-" json:"pemenang,omitempty"`
}
