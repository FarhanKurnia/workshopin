# 🛠 Dokumentasi Teknis Workshopin (Fullstack)

Workshopin adalah platform komunitas untuk pendaftaran dan pembayaran acara/workshop kreatif. Dokumentasi ini dibuat untuk memudahkan pengembang baru dalam memahami arsitektur dan standar pengembangan di proyek ini.

---

## 🏗 1. Backend (Golang - Gin)

Backend menggunakan **Layered Architecture** (Arsitektur Berlapis) untuk memastikan kode modular, mudah diuji, dan skalabel.

### Stack Teknologi
- **Framework:** Gin Gonic
- **ORM:** GORM (MySQL)
- **Konfigurasi:** Viper (YAML & Env)
- **Logger:** Zap Logger
- **Dokumentasi API:** Swagger (swaggo)
- **Autentikasi:** JWT (Access & Refresh Token)

### Struktur Folder
```text
backend/
├── cmd/api/            # Entry point (main.go)
├── internal/
│   ├── models/         # Definisi tabel database (GORM structs)
│   ├── repositories/   # Layer akses DB (SQL queries)
│   ├── services/       # Layer logika bisnis & validasi
│   ├── handlers/       # Layer HTTP (parsing request & response)
│   ├── routes/         # Definisi endpoint API & middleware
│   ├── dto/            # Data Transfer Object (request/response body)
│   └── constants/      # Status, Roles, dan string statis lainnya
├── pkg/                # Utility (Pagination, Response format, Logger)
└── docs/               # Dokumentasi Swagger (OpenAPI)
```

### Flow Penambahan Fitur Baru (CRUD)
Misal Anda ingin menambah fitur **"Category"**:
1.  **Model:** Tambah struct di `internal/models/category.go`. Ingat gunakan `generateUUIDShort(tx)` untuk PK.
2.  **DTO:** Definisikan request & response body di `internal/dto/category_dto.go`.
3.  **Repository:** Buat interface & implementasi di `internal/repositories/category_repository.go`.
4.  **Service:** Buat logika bisnis di `internal/services/category_service.go`.
5.  **Handler:** Tangani request HTTP di `internal/handlers/category_handler.go`.
6.  **Route:** Daftarkan handler ke router di `internal/routes/routes.go`.
7.  **Swagger:** Tambahkan komentar di atas Handler dan jalankan `swag init` untuk update dokumentasi.

### Keamanan & Database
- **ID vs UUID:** Database menggunakan `BIGINT` untuk Primary Key (relasi internal), namun API **wajib** menggunakan `UUID` (string) untuk publik demi alasan keamanan.
- **RBAC:** Gunakan middleware `RequireRole(constants.RoleAdmin)` di file `routes.go` untuk membatasi akses.

---

## 🎨 2. Frontend (React - Vite)

Frontend dibangun dengan **React + TypeScript** menggunakan standar modern dan performa tinggi.

### Stack Teknologi
- **Build Tool:** Vite
- **Styling:** Tailwind CSS 4.0 (Modern CSS-first approach)
- **Routing:** React Router 7
- **Form:** React Hook Form + Zod (Validation)
- **Icons:** Lucide React
- **API Client:** Fetch API dengan wrapper di `src/lib/api.ts`

### Struktur Folder
```text
frontend/src/
├── components/
│   ├── ui/             # Komponen atomik (Button, Input, Badge)
│   ├── layouts/        # Template halaman (AuthLayout, DashboardLayout)
│   └── dashboard/      # Komponen khusus halaman dashboard
├── pages/              # Komponen halaman utama (modul: user, organizer, public)
├── services/           # Logika komunikasi API Backend (fetch calls)
├── types/              # Definisi interface TypeScript (selaras dengan DTO Backend)
├── routes/             # Konfigurasi rute aplikasi (index.tsx)
├── contexts/           # Global state (AuthContext)
└── lib/                # Konfigurasi library (konfigurasi axios/fetch)
```

### Flow Penambahan Fitur Baru
Misal Anda ingin menambah halaman **"Daftar Event"**:
1.  **Type:** Definisikan interface data di `src/types/event.ts`.
2.  **Service:** Buat fungsi fetch di `src/services/events.ts` menggunakan `apiGetPaginated`.
3.  **Route:** Daftarkan path baru di `src/routes/index.tsx`. Tentukan apakah masuk ke `SharedLayout` (publik) atau `DashboardLayout` (privat).
4.  **Page:** Buat komponen halaman di `src/pages/`.
    - Gunakan `useEffect` untuk memanggil service.
    - Gunakan komponen dari `src/components/ui` untuk menjaga konsistensi UI.

### Styling (Tailwind 4)
Proyek ini menggunakan Tailwind 4 yang menggunakan `@theme` block di CSS. Jangan edit konfigurasi di file JS, tapi edit di `src/styles/globals.css`.

---

## 📡 3. Standar API Response

Setiap response dari backend harus mengikuti format dari `pkg/response`:

**Response Sukses:**
```json
{
  "success": true,
  "message": "Success",
  "data": { "id": "...", "name": "..." }
}
```

**Response Error:**
```json
{
  "success": false,
  "message": "Nama kategori sudah ada",
  "errors": "field validation error"
}
```

---

## ⚙️ 4. Cara Menjalankan Project (Setup)

### Backend
1. Pastikan sudah install Go (v1.23+) dan MySQL.
2. `cd backend`
3. `cp .env.example .env` (sesuaikan konfigurasi DB)
4. `go mod download`
5. Jalankan `air` (jika sudah install) atau `go run cmd/api/main.go`.

### Frontend
1. `cd frontend`
2. `npm install`
3. `npm run dev`
4. Akses di `http://localhost:5173`.

---

## 📝 5. Catatan Penting untuk Developer
- **Clean Code:** Pastikan Service tidak tahu tentang HTTP (Gin context), dan Handler tidak tahu tentang SQL (GORM).
- **Naming:** Gunakan `snake_case` untuk JSON dan `PascalCase` untuk Go struct.
- **Validasi:** Selalu gunakan Zod di frontend dan `validator/v10` di backend DTO.
