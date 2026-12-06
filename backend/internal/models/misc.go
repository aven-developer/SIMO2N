package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RiwayatJuara — padanan App\Models\RiwayatJuara. Collection: riwayat_juara.
type RiwayatJuara struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Nisn          string             `bson:"nisn,omitempty" json:"nisn,omitempty"`
	NamaLengkap   string             `bson:"nama_lengkap" json:"nama_lengkap"`
	TanggalLahir  *time.Time         `bson:"tanggal_lahir,omitempty" json:"tanggal_lahir,omitempty"`
	Tingkat       string             `bson:"tingkat" json:"tingkat"` // nasional | internasional
	Tahun         int                `bson:"tahun" json:"tahun"`
	CabangLomba   string             `bson:"cabang_lomba" json:"cabang_lomba"`
	Peringkat     string             `bson:"peringkat,omitempty" json:"peringkat,omitempty"`
	SumberData    string             `bson:"sumber_data,omitempty" json:"sumber_data,omitempty"`
}

// VerifikasiLog — padanan App\Models\VerifikasiLog. Collection: verifikasi_logs.
type VerifikasiLog struct {
	ID                       primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PesertaID                primitive.ObjectID `bson:"peserta_id" json:"peserta_id"`
	DiverifikasiOleh         primitive.ObjectID `bson:"diverifikasi_oleh" json:"diverifikasi_oleh"`
	HasilRiwayatJuara        string             `bson:"hasil_riwayat_juara" json:"hasil_riwayat_juara"`
	HasilKelengkapanPelatih  string             `bson:"hasil_kelengkapan_pelatih" json:"hasil_kelengkapan_pelatih"`
	StatusAkhir              string             `bson:"status_akhir" json:"status_akhir"`
	Catatan                  string             `bson:"catatan,omitempty" json:"catatan,omitempty"`
	CreatedAt                time.Time          `bson:"created_at" json:"created_at"`
}

// Berita — padanan App\Models\Berita. Collection: berita.
type Berita struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Judul           string             `bson:"judul" json:"judul"`
	Konten          string             `bson:"konten" json:"konten"`
	Kategori        string             `bson:"kategori,omitempty" json:"kategori,omitempty"`
	GambarPath      string             `bson:"gambar_path,omitempty" json:"gambar_path,omitempty"`
	DibuatOleh      primitive.ObjectID `bson:"dibuat_oleh" json:"dibuat_oleh"`
	TanggalPublish  time.Time          `bson:"tanggal_publish" json:"tanggal_publish"`

	Penulis *User `bson:"-" json:"penulis,omitempty"`
}

// PengaturanSistem — pengaturan global aplikasi (single document).
type PengaturanSistem struct {
	ID                       primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	BukaPendaftaranPeserta   bool               `bson:"buka_pendaftaran_peserta" json:"buka_pendaftaran_peserta"`
	AksesPenilaianJuri       bool               `bson:"akses_penilaian_juri" json:"akses_penilaian_juri"`
	TampilkanPengumumanJuara bool               `bson:"tampilkan_pengumuman_juara" json:"tampilkan_pengumuman_juara"`
	DiubahOleh               primitive.ObjectID `bson:"diubah_oleh,omitempty" json:"diubah_oleh,omitempty"`
	DiubahPada               time.Time          `bson:"diubah_pada" json:"diubah_pada"`
}

// PersonalAccessToken — padanan token Sanctum, disimpan di MongoDB persis
// seperti App\Models\PersonalAccessToken di versi Laravel. TokenHash adalah
// SHA-256 dari bagian rahasia token; nilai mentahnya hanya dikirim satu kali
// ke client saat login, tidak pernah disimpan.
type PersonalAccessToken struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	UserID      primitive.ObjectID `bson:"user_id"`
	Name        string             `bson:"name"`
	TokenHash   string             `bson:"token_hash"`
	CreatedAt   time.Time          `bson:"created_at"`
	LastUsedAt  *time.Time         `bson:"last_used_at,omitempty"`
}
