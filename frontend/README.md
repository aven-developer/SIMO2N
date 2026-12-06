# SIMO2SN Frontend — React + Vite

Aplikasi web SIMO2SN, sudah tersambung ke backend Laravel + MongoDB
(lihat `SIMO2SN-Backend-Laravel-MongoDB.zip` dari langkah sebelumnya).

## Cara Menjalankan

```bash
# 1. Install dependency
npm install

# 2. (opsional) atur alamat backend kalau bukan http://localhost:8000/api
cp .env.example .env
# lalu edit VITE_API_BASE_URL di .env

# 3. Jalankan
npm run dev
```

Aplikasi jalan di `http://localhost:5173`. Pastikan backend Laravel sudah aktif
(`php artisan serve`) sebelum login.

## Akun Contoh (dari seeder backend)

| Role | Email | Password |
|---|---|---|
| Admin Verifikator | admin@dindik-jatim.go.id | password123 |
| Operator Sekolah | operator@smpn1kraksaan.sch.id | password123 |

Atau buat akun baru langsung dari layar login (tombol "Belum punya akun? Daftar").

## Struktur

```
simo2sn-frontend/
├─ index.html
├─ package.json
├─ vite.config.js
├─ .env.example        -> alamat backend, salin jadi .env
└─ src/
   ├─ main.jsx          -> entry point React
   ├─ index.css         -> reset CSS dasar
   └─ App.jsx           -> seluruh aplikasi (login, dashboard, pendaftaran,
                            verifikasi, informasi, profil) + pemanggilan API
```

## Mengatasi CORS

Kalau muncul error CORS saat memanggil API dari `localhost:5173`, di backend
Laravel pastikan `CORS_ALLOWED_ORIGINS` di `.env` backend menyertakan
`http://localhost:5173` (sudah disiapkan defaultnya di `.env.example` backend).

## Build untuk Produksi

```bash
npm run build
```
Hasilnya ada di folder `dist/` — tinggal diunggah ke hosting statis mana pun
(Vercel, Netlify, Nginx, dsb). Jangan lupa set `VITE_API_BASE_URL` ke alamat
backend produksi sebelum build.
