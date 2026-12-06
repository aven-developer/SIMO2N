package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Peserta — padanan App\Models\Peserta. Collection: peserta.
//
// Catatan soal enkripsi: Laravel meng-cast field `nik` sebagai 'encrypted'
// (dienkripsi otomatis oleh APP_KEY sebelum disimpan). Go tidak punya cast
// otomatis semacam itu, jadi NIK di sini dienkripsi/didekripsi secara
// eksplisit lewat internal/services/crypto.go — lihat EncryptNIK/DecryptNIK
// yang dipanggil di handler, bukan otomatis di model.
type Peserta struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	SekolahID          primitive.ObjectID `bson:"sekolah_id" json:"sekolah_id"`
	CabangLombaID      primitive.ObjectID `bson:"cabang_lomba_id" json:"cabang_lomba_id"`
	NamaLengkap        string             `bson:"nama_lengkap" json:"nama_lengkap"`
	Nisn               string             `bson:"nisn" json:"nisn"`
	Nik                string             `bson:"nik" json:"-"` // tersimpan terenkripsi, tidak pernah diekspos mentah lewat JSON
	TanggalLahir       time.Time          `bson:"tanggal_lahir" json:"tanggal_lahir"`
	JenisKelamin       string             `bson:"jenis_kelamin" json:"jenis_kelamin"` // L | P
	StatusVerifikasi   string             `bson:"status_verifikasi" json:"status_verifikasi"`
	VerificationNotes  string             `bson:"verification_notes,omitempty" json:"verification_notes,omitempty"`
	CreatedAt          time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt          time.Time          `bson:"updated_at,omitempty" json:"updated_at,omitempty"`

	// Field relasi, diisi manual oleh handler lewat lookup terpisah (bukan
	// auto-eager-load seperti Eloquent ->with()). omitempty supaya tidak
	// muncul kalau tidak sengaja di-load.
	Sekolah        *Sekolah        `bson:"-" json:"sekolah,omitempty"`
	CabangLomba    *CabangLomba    `bson:"-" json:"cabang_lomba,omitempty"`
	Pelatih        *Pelatih        `bson:"-" json:"pelatih,omitempty"`
	Dokumen        []Dokumen       `bson:"-" json:"dokumen,omitempty"`
	VerifikasiLogs []VerifikasiLog `bson:"-" json:"verifikasi_logs,omitempty"`
}

// Dokumen — padanan App\Models\Dokumen. Collection: dokumen.
type Dokumen struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PesertaID     primitive.ObjectID `bson:"peserta_id" json:"peserta_id"`
	JenisDokumen  string             `bson:"jenis_dokumen" json:"jenis_dokumen"`
	FilePath      string             `bson:"file_path" json:"file_path"`
	StatusUpload  string             `bson:"status_upload" json:"status_upload"`
}
