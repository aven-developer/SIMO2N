package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User — padanan App\Models\User. Collection: users.
type User struct {
	ID         primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	Nama       string              `bson:"nama" json:"nama"`
	Email      string              `bson:"email" json:"email"`
	Password   string              `bson:"password" json:"-"`
	Role       string              `bson:"role" json:"role"` // sekolah | verifikator | admin_provinsi
	SekolahID  *primitive.ObjectID `bson:"sekolah_id,omitempty" json:"sekolah_id,omitempty"`
	FotoProfil      string              `bson:"foto_profil,omitempty" json:"foto_profil,omitempty"`
	FcmToken        string              `bson:"fcm_token,omitempty" json:"-"`
	EmailVerifiedAt *time.Time          `bson:"email_verified_at,omitempty" json:"email_verified_at,omitempty"`
}

// Otp — model untuk menyimpan kode verifikasi
type Otp struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"-"`
	Email     string             `bson:"email" json:"email"`
	Code      string             `bson:"code" json:"code"`
	ExpiresAt time.Time          `bson:"expires_at" json:"expires_at"`
}

func (u *User) IsAdminProvinsi() bool {
	return u.Role == "admin_provinsi"
}

func (u *User) IsVerifikator() bool {
	return u.Role == "verifikator" || u.Role == "admin_provinsi"
}

func (u *User) IsJuri() bool {
	return u.Role == "juri"
}

// Sekolah — padanan App\Models\Sekolah. Collection: sekolah.
type Sekolah struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	NamaSekolah    string             `bson:"nama_sekolah" json:"nama_sekolah"`
	Npsn           string             `bson:"npsn" json:"npsn"`
	KabupatenKota  string             `bson:"kabupaten_kota" json:"kabupaten_kota"`
	Alamat         string             `bson:"alamat,omitempty" json:"alamat,omitempty"`
	NoTelp         string             `bson:"no_telp,omitempty" json:"no_telp,omitempty"`
}
