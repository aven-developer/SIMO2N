package main

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ensureIndexes membuat index yang sama dengan yang didefinisikan di
// database/migrations/*.php versi Laravel (Schema::create dengan
// ->unique()/->index()). MongoDB schemaless, jadi ini murni soal index,
// bukan skema kolom.
func ensureIndexes(ctx context.Context, database *mongo.Database) {
	type idxDef struct {
		collection string
		keys       bson.D
		unique     bool
	}

	defs := []idxDef{
		{"sekolah", bson.D{{Key: "npsn", Value: 1}}, true},
		{"sekolah", bson.D{{Key: "kabupaten_kota", Value: 1}}, false},

		{"users", bson.D{{Key: "email", Value: 1}}, true},
		{"users", bson.D{{Key: "sekolah_id", Value: 1}}, false},

		{"cabang_lomba", bson.D{{Key: "tahun_ajaran", Value: 1}}, false},

		{"peserta", bson.D{{Key: "nisn", Value: 1}}, true},
		{"peserta", bson.D{{Key: "sekolah_id", Value: 1}}, false},
		{"peserta", bson.D{{Key: "cabang_lomba_id", Value: 1}}, false},
		{"peserta", bson.D{{Key: "status_verifikasi", Value: 1}}, false},

		{"pelatih", bson.D{{Key: "peserta_id", Value: 1}}, true},

		{"dokumen", bson.D{{Key: "peserta_id", Value: 1}}, false},

		{"riwayat_juara", bson.D{{Key: "nisn", Value: 1}}, false},
		{"riwayat_juara", bson.D{{Key: "nama_lengkap", Value: 1}}, false},

		{"verifikasi_logs", bson.D{{Key: "peserta_id", Value: 1}}, false},
		{"verifikasi_logs", bson.D{{Key: "diverifikasi_oleh", Value: 1}}, false},

		{"berita", bson.D{{Key: "dibuat_oleh", Value: 1}}, false},
		{"berita", bson.D{{Key: "tanggal_publish", Value: 1}}, false},

		{"personal_access_tokens", bson.D{{Key: "user_id", Value: 1}}, false},
	}

	for _, d := range defs {
		model := mongo.IndexModel{Keys: d.keys}
		if d.unique {
			model.Options = options.Index().SetUnique(true)
		}
		if _, err := database.Collection(d.collection).Indexes().CreateOne(ctx, model); err != nil {
			log.Printf("Peringatan: gagal membuat index di %s: %v", d.collection, err)
		}
	}
}
