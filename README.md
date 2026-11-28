# test-sharingvision-fullstack

Aplikasi fullstack untuk manajemen artikel (Post Article) menggunakan Golang, MySQL, dan React TypeScript.

- **Live Frontend**: https://sharingvision-article-web.vercel.app
- **Live Backend API**: https://sharingvision-article-api.vercel.app
- **Backend**: Golang (`net/http`) + MySQL
- **Frontend**: React + TypeScript (Vite)
- **Postman Collection**: `postman/Sharing_Vision_Article_API.postman_collection.json`

## Struktur Folder

```text
test-sharingvision-fullstack/
├── backend/
│   ├── cmd/
│   │   ├── api/main.go
│   │   └── migrate/main.go
│   ├── database/init.sql
│   ├── internal/
│   ├── migrations/
│   ├── Dockerfile
│   ├── go.mod
│   └── .env.example
├── frontend/
│   ├── src/
│   ├── package.json
│   ├── vercel.json
│   └── .env.example
├── postman/
│   └── Sharing_Vision_Article_API.postman_collection.json
└── docker-compose.yml
```

## Prasyarat

- Go 1.22+ (atau Docker Desktop)
- Node.js 18+ & npm
- MySQL 8.0+ (XAMPP / MySQL Server / Docker)

## Cara Running Lokal

Clone repository terlebih dahulu:
```bash
git clone https://github.com/azmrfii/test-sharingvision-fullstack.git
cd test-sharingvision-fullstack
```

### 1. Setup Database & Backend

**Opsi A — Menggunakan Docker Compose (MySQL + Backend otomatis):**
```bash
docker compose up -d --build
```
Database `article` dan tabel `posts` akan terbuat otomatis. Backend berjalan di `http://localhost:8080`.
Untuk menghentikan container:
```bash
docker compose down
```

**Opsi B — Manual dengan Go & MySQL lokal:**

Jalankan migrasi menggunakan Go:
```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/migrate up
```
(Untuk rollback tabel: `go run ./cmd/migrate down`. Atau import manual file `backend/database/init.sql` ke MySQL.)

Sesuaikan kredensial MySQL pada `backend/.env`, lalu jalankan server:
```bash
go run ./cmd/api
```
Backend berjalan di `http://localhost:8080`.

### 2. Jalankan Frontend (React + TypeScript)

```bash
cd frontend
cp .env.example .env
npm install
npm run dev
```
Frontend berjalan di `http://localhost:5173`.

## API Endpoints

| Method | Endpoint | Deskripsi |
| --- | --- | --- |
| `POST` | `/article/` | Membuat artikel baru |
| `GET` | `/article/{limit}/{offset}` | Menampilkan daftar artikel dengan paging (opsional `?status=publish\|draft\|thrash`) |
| `GET` | `/article/{id}` | Menampilkan detail artikel berdasarkan ID |
| `PUT` / `PATCH` / `POST` | `/article/{id}` | Mengubah data artikel berdasarkan ID |
| `DELETE` | `/article/{id}` | Menghapus artikel berdasarkan ID |

### Validasi Request (Create & Update)
- `title`: wajib diisi, minimal 20 karakter, maksimal 200 karakter
- `content`: wajib diisi, minimal 200 karakter
- `category`: wajib diisi, minimal 3 karakter, maksimal 100 karakter
- `status`: wajib diisi, pilihan: `publish`, `draft`, `thrash`

### Postman Collection
Import file `postman/Sharing_Vision_Article_API.postman_collection.json` ke Postman. Atur variable `base_url` jika menggunakan URL selain `http://localhost:8080`.

## Opsi Deploy Gratis

1. **Database MySQL Gratis**:
   - **Aiven for MySQL** (Free plan, tanpa kartu kredit) atau **TiDB Cloud Serverless** (MySQL-compatible, gratis, pakai `DB_TLS=true`).
2. **Backend Golang Gratis**:
   - **Render** (Web Service - Free tier, pilih `Docker`, Root Directory: `backend`, set env `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_TLS=true`, `AUTO_MIGRATE=true`, `CORS_ORIGIN=*`).
   - Alternatif: **Koyeb** (Free tier, support Dockerfile langsung dari GitHub).
3. **Frontend React Gratis**:
   - **Vercel** atau **Netlify** (import repo GitHub, set Root Directory ke `frontend`, tambahkan Environment Variable `VITE_API_BASE_URL=https://<url-backend-anda>`).
