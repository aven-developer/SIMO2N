# O2SN Provinsi — Backend (Go)

Hasil konversi backend `o2sn-backend` (Laravel 11 + MongoDB) ke Go, memakai
**Gin** + **mongo-driver resmi**. Semua endpoint, aturan role, dan alur
bisnis (verifikasi peserta, cek riwayat juara, laporan PDF/Excel, notifikasi
FCM) dipertahankan sama persis dengan versi Laravel.

## Struktur proyek

```
cmd/
  server/     entrypoint API (main.go)
  seed/       padanan `php artisan db:seed` + pembuatan index
internal/
  config/     baca .env
  db/         koneksi MongoDB
  models/     struct padanan Eloquent model
  middleware/ auth (Sanctum-like token) & role check
  handlers/   padanan tiap Controller Laravel
  services/   token, enkripsi NIK, FCM, PDF, Excel
  response/   helper format JSON {status, pesan, data}
  mongoutil/  helper pagination
uploads/      penyimpanan file lokal (padanan storage/app/public)
```

## Setup

1. Install Go 1.22+ dan pastikan MongoDB berjalan (lokal atau Atlas).
2. `cp .env.example .env` lalu isi `MONGODB_URI`, `APP_KEY` (untuk enkripsi
   NIK — isi string acak minimal 32 karakter), dan `FIREBASE_CREDENTIALS`
   kalau ingin push notification aktif.
3. **Container ini tidak punya akses internet**, jadi dependency belum
   di-download. Di mesin Anda yang terhubung internet, jalankan:
   ```
   go mod tidy
   ```
   Ini akan mengisi `go.sum` dan mengunci versi persis semua dependency
   (gin, mongo-driver, excelize, fpdf, firebase-admin, dst — lihat go.mod).
4. Seed data awal (sekolah, cabang lomba, user demo, index MongoDB):
   ```
   go run ./cmd/seed
   ```
5. Jalankan server:
   ```
   go run ./cmd/server
   ```
   Default di `http://localhost:8000`, semua endpoint di bawah `/api/v1/...`
   — sama persis dengan `routes/api.php` versi Laravel, jadi **aplikasi
   Android tidak perlu diubah** selama base URL-nya diarahkan ke server Go
   ini.

Login demo (dari seeder): `admin@o2sn-provinsi.go.id` / `password123`, dst
— sama seperti `DatabaseSeeder.php`.

## Pemetaan dari versi Laravel

| Laravel | Go |
|---|---|
| Route + Controller | Gin (`cmd/server/main.go` + `internal/handlers/*.go`) |
| Eloquent Model (`mongodb/laravel-mongodb`) | struct + query manual (`internal/models`, `mongo-driver`) |
| `->with(['sekolah', 'cabangLomba', 'pelatih'])` | aggregation pipeline `$lookup` (lihat `pesertaLookupPipeline` di `peserta.go`) |
| Sanctum (`auth:sanctum`) | token opaque `{id}\|{secret}`, hash SHA-256 tersimpan di collection `personal_access_tokens` (`internal/middleware/auth.go`) |
| Middleware `role:...` | `middleware.RequireRole(...)` |
| Cast `'nik' => 'encrypted'` | `internal/services/crypto.go` (AES-256-GCM eksplisit, dipanggil manual di handler) |
| `Model::paginate()` | `internal/mongoutil/paginate.go`, bentuk JSON tetap `{current_page, data, per_page, total, last_page}` |
| `barryvdh/laravel-dompdf` | `github.com/go-pdf/fpdf` (`internal/services/pdf.go`) — di-generate lewat drawing tabel, bukan render HTML |
| `maatwebsite/excel` | `github.com/xuri/excelize/v2` (`internal/services/excel.go`) |
| `kreait/laravel-firebase` | Firebase Admin SDK resmi Go, `firebase.google.com/go/v4` (`internal/services/fcm.go`) |
| `DB::transaction()` di `VerifikasiController::finalisasi` | `mongo.Client.StartSession()` + `session.WithTransaction()` |
| `database/seeders/DatabaseSeeder.php` | `cmd/seed/main.go` |
| Disk `public` (`storage/app/public`) | folder `uploads/`, disajikan lewat `router.Static("/storage", ...)` |

## Catatan penting

- **Transaksi MongoDB** (di endpoint finalisasi verifikasi) hanya berjalan
  kalau MongoDB dikonfigurasi sebagai *replica set* (default di MongoDB
  Atlas). Untuk MongoDB standalone lokal, kode akan otomatis fallback ke
  operasi berurutan tanpa transaksi — persis seperti catatan yang sudah ada
  di kode Laravel aslinya.
- **PDF laporan** tidak lagi berbasis template HTML (Blade) — `fpdf`
  menggambar tabel secara langsung. Tampilannya sudah disamakan (judul,
  filter status, kolom yang sama), tapi kalau butuh layout HTML yang lebih
  kompleks di masa depan, pertimbangkan `chromedp` (headless Chrome) sebagai
  gantinya.
- **go.sum belum ada** karena sandbox ini tanpa akses internet — wajib
  jalankan `go mod tidy` di lingkungan Anda sebelum build/run pertama kali.
- Belum ada file test Go (versi Laravel punya `VerifikasiRiwayatJuaraTest.php`).
  Kalau perlu, saya bisa tambahkan test berikutnya menggunakan
  `testcontainers-go` atau MongoDB in-memory untuk `internal/handlers`.
