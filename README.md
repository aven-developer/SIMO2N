# SIMO2N — Sistem Informasi Manajemen O2SN Provinsi

Sistem Informasi Pendaftaran, Verifikasi Kelayakan Otomatis, Penilaian Juri, Bagan Turnamen, Penetapan Juara, serta Cetak Dokumen & Laporan O2SN Tingkat Provinsi (`SEC-O2SN`).

## Struktur Proyek

```text
SIMO2N/
├── frontend/   # Web App (React + Vite)
└── backend/    # REST API Server (Go + Gin + MongoDB)
```

## Menjalankan Lokal

### 1. Backend (`backend/`)
1. Pastikan Go 1.22+ dan MongoDB berjalan di `127.0.0.1:27017`.
2. Salin `backend/.env.example` menjadi `backend/.env`, lalu sesuaikan `MONGODB_URI` dan `APP_KEY`.
3. Download dependensi dan jalankan:
   ```bash
   cd backend
   go mod tidy
   go run ./cmd/seed    # opsional: isi data demo awal
   go run ./cmd/server  # berjalan di http://localhost:8000
   ```

### 2. Frontend (`frontend/`)
1. Salin `frontend/.env.example` menjadi `frontend/.env` dan pastikan mengarah ke `http://localhost:8000/api/v1`:
   ```env
   VITE_API_BASE_URL=http://localhost:8000/api/v1
   ```
2. Install dependensi dan jalankan:
   ```bash
   cd frontend
   npm install
   npm run dev          # berjalan di http://localhost:5173
   ```
