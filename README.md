# Workshopin — Platform Komunitas Workshop & Event

Workshopin adalah platform pendaftaran dan pembayaran acara komunitas yang dirancang untuk memfasilitasi workshop kreatif, komunitas sosial, hobi, hingga olahraga. Proyek ini dibangun dengan fokus pada skalabilitas, keamanan, dan pengalaman pengguna yang modern.

## 🚀 Fitur Utama

- **Manajemen Event:** CRUD event (draft, publish, complete, cancel).
- **Sistem Tiket:** Berbagai tingkatan tiket dengan kuota yang terkendali.
- **Pendaftaran Peserta:** Alur registrasi yang mudah bagi peserta.
- **Sistem Pembayaran:** Integrasi siap-pakai dengan payment gateway (Xendit/Midtrans).
- **Dashboard Penyelenggara (Organizer):** Lacak pendaftaran, manajemen peserta, dan riwayat pendapatan.
- **Settlement & Payout:** Pengajuan pencairan dana bagi penyelenggara acara.
- **Manajemen User:** Sistem peran (Admin, Organizer, Participant) berbasis JWT.

## 🛠 Tech Stack

### Backend (Go)
- **Framework:** Gin Gonic
- **ORM:** GORM (MySQL)
- **Auth:** JWT
- **Lainnya:** Viper (Config), Zap (Logging), Swaggo (API Docs)

### Frontend (React)
- **Build Tool:** Vite
- **Bahasa:** TypeScript
- **Styling:** Tailwind CSS 4.0
- **Routing:** React Router 7
- **Form:** React Hook Form + Zod

## 🏁 Memulai Cepat

### Prasyarat
- Go 1.23 atau lebih tinggi
- Node.js & npm
- MySQL

### Setup Backend
1. Masuk ke direktori backend: `cd backend`
2. Salin environment: `cp .env.example .env` (sesuaikan konfigurasi database)
3. Jalankan aplikasi: `go run cmd/api/main.go` atau gunakan `air` untuk hot reload.

### Setup Frontend
1. Masuk ke direktori frontend: `cd frontend`
2. Install dependensi: `npm install`
3. Jalankan aplikasi: `npm run dev`
4. Buka di browser: `http://localhost:5173`

## 📖 Dokumentasi Lanjutan

Untuk detail arsitektur, standar kode, dan cara menambahkan fitur baru, silakan baca:
👉 [**TECHNICAL_DOCS.md**](./TECHNICAL_DOCS.md)

---
Dibuat dengan ❤️ untuk komunitas kreatif.
