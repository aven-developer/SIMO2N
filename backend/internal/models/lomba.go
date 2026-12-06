package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// CabangLomba — padanan App\Models\CabangLomba. Collection: cabang_lomba.
type CabangLomba struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	NamaCabang       string             `bson:"nama_cabang" json:"nama_cabang"`
	KuotaPerSekolah  int                `bson:"kuota_per_sekolah" json:"kuota_per_sekolah"`
	StatusAktif      bool               `bson:"status_aktif" json:"status_aktif"`
	TahunAjaran      string             `bson:"tahun_ajaran,omitempty" json:"tahun_ajaran,omitempty"`
}

// Pelatih — padanan App\Models\Pelatih. Collection: pelatih.
type Pelatih struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PesertaID          primitive.ObjectID `bson:"peserta_id" json:"peserta_id"`
	NamaLengkap        string             `bson:"nama_lengkap" json:"nama_lengkap"`
	NipNuptk           string             `bson:"nip_nuptk,omitempty" json:"nip_nuptk,omitempty"`
	NoHp               string             `bson:"no_hp" json:"no_hp"`
	NoSertifikat       string             `bson:"no_sertifikat,omitempty" json:"no_sertifikat,omitempty"`
	StatusKelengkapan  bool               `bson:"status_kelengkapan" json:"status_kelengkapan"`
}

// HitungKelengkapan — padanan Pelatih::hitungKelengkapan() di model Laravel.
func (p *Pelatih) HitungKelengkapan() bool {
	return p.NamaLengkap != "" && p.NipNuptk != "" && p.NoHp != ""
}
