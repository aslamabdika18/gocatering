# GoCatering
# 🍱 Catering Management REST API

REST API untuk pengelolaan bisnis katering — mulai dari manajemen kategori & menu, hingga proses pemesanan (order) oleh pelanggan. Dibangun dengan Go (Gin) dan PostgreSQL, mengikuti prinsip clean architecture (handler → usecase → repository) yang dipisah per domain/modul.

![Go Version](https://img.shields.io/badge/Go-1.26.3-00ADD8?logo=go)
![Gin](https://img.shields.io/badge/Framework-Gin-008ECF)
![PostgreSQL](https://img.shields.io/badge/Database-PostgreSQL-4169E1?logo=postgresql)
![License](https://img.shields.io/badge/License-MIT-green)

---

## 📋 Daftar Isi

- [Tentang Project](#-tentang-project)
- [Fitur](#-fitur)
- [Tech Stack](#-tech-stack)
- [Skema Database (ERD)](#-skema-database-erd)
- [Struktur Folder](#-struktur-folder)
- [Instalasi & Menjalankan Secara Lokal](#-instalasi--menjalankan-secara-lokal)
- [Environment Variables](#-environment-variables)
- [Database Migration](#-database-migration)
- [Autentikasi](#-autentikasi)
- [Dokumentasi API (Swagger)](#-dokumentasi-api-swagger)
- [Daftar Endpoint](#-daftar-endpoint)
- [Deployment](#-deployment)
- [Roadmap](#-roadmap)
- [Kontribusi](#-kontribusi)
- [Lisensi](#-lisensi)
- [Kontak](#-kontak)

---

## 📖 Tentang Project

**Catering Management REST API** dirancang untuk membantu proses operasional bisnis katering secara terstruktur dan aman melalui REST API yang dapat diakses oleh client (web/mobile). Sistem ini mengelola dua peran utama:

| Role | Deskripsi | Hak Akses |
|---|---|---|
| **Admin** | Pengelola katering | Kelola kategori, menu, lihat & update semua order, kelola data master |
| **Customer** | Pelanggan yang memesan katering | Register, login, lihat menu, membuat order, melihat order miliknya sendiri |

---

## ✨ Fitur

- 🔐 Autentikasi & otorisasi berbasis JWT
- 🗂️ CRUD Kategori Menu
- 🍽️ CRUD Menu Item
- 🧾 Proses pemesanan (Order & Order Item) dengan perhitungan subtotal & total otomatis
- 💳 CRUD Metode Pembayaran (data master tanpa relasi)
- 📦 Response API konsisten dalam format JSON, termasuk penanganan error
- 📄 Dokumentasi API lengkap (README + Swagger)

---

## 🛠️ Tech Stack

| Komponen | Pilihan |
|---|---|
| Bahasa | Go `1.26.3` |
| Framework | [Gin](https://github.com/gin-gonic/gin) |
| Database | PostgreSQL |
| DB Driver | `database/sql` + [`lib/pq`](https://github.com/lib/pq) |
| Env Loader | [`godotenv`](https://github.com/joho/godotenv) |
| Auth | JWT |
| Deployment | Railway |
| API Docs | Swagger |
| Version Control | Git & GitHub |

---

## 🗄️ Skema Database (ERD)

```mermaid
erDiagram
    USERS ||--o{ ORDERS : places
    ORDERS ||--o{ ORDER_ITEMS : contains
    MENU_ITEMS ||--o{ ORDER_ITEMS : "ordered as"
    CATEGORIES ||--o{ MENU_ITEMS : has

    USERS {
        int id PK
        string name
        string email
        string password
        string role
    }
    CATEGORIES {
        int id PK
        string name
        string description
    }
    MENU_ITEMS {
        int id PK
        int category_id FK
        string name
        string description
        decimal price
        int stock
    }
    ORDERS {
        int id PK
        int user_id FK
        date order_date
        string status
        decimal total_price
    }
    ORDER_ITEMS {
        int id PK
        int order_id FK
        int menu_item_id FK
        int qty
        decimal subtotal
    }
    PAYMENT_METHODS {
        int id PK
        string name
        boolean is_active
    }
```

> `payment_methods` merupakan tabel master data yang sengaja tidak berelasi ke tabel lain.

**Relasi:**
- `users` 1—N `orders`
- `categories` 1—N `menu_items`
- `orders` 1—N `order_items`
- `menu_items` 1—N `order_items`

---

## 📁 Struktur Folder

```
gocatering/
├── main.go
├── config/
│   └── config.go            # koneksi Postgres, load .env
├── database/
│   └── migrate.go           # menjalankan migration
├── middleware/
│   └── auth.go              # JWT middleware
├── migrations/               # SQL migration per tabel
├── modules/
│   ├── user/
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── usecase.go
│   │   └── route.go
│   ├── category/
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── usecase.go
│   │   └── route.go
│   ├── menu/
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── usecase.go
│   │   └── route.go
│   ├── order/
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── usecase.go
│   │   └── route.go
│   └── payment/
│       ├── handler.go
│       ├── model.go
│       ├── repository.go
│       ├── usecase.go
│       └── route.go
├── docker-compose.yml         # Postgres untuk dev lokal
├── go.mod
├── go.sum
├── .env.example
└── README.md
```

Setiap modul mendaftarkan route-nya sendiri lewat `route.go` (misal `func RegisterRoutes(rg *gin.RouterGroup, h *Handler)`), lalu dipanggil satu per satu di `main.go`.

---

## 🚀 Instalasi & Menjalankan Secara Lokal

### Prasyarat

- [Go](https://go.dev/dl/) versi `1.26.3` atau lebih baru
- [PostgreSQL](https://www.postgresql.org/download/) (atau Docker, jika menggunakan `docker-compose.yml`)
- [Git](https://git-scm.com/)

### Langkah-langkah

1. **Clone repository**

   ```bash
   git clone git@github.com:aslamabdika18/gocatering.git
   cd gocatering
   ```

2. **Salin file environment**

   ```bash
   cp .env.example .env
   ```

   Sesuaikan nilai variabel di `.env` (lihat [Environment Variables](#-environment-variables)).

3. **Jalankan PostgreSQL** (opsional, via Docker)

   ```bash
   docker compose up -d
   ```

4. **Install dependency**

   ```bash
   go mod tidy
   ```

5. **Jalankan aplikasi**

   ```bash
   go run main.go
   ```

   Migration akan dijalankan otomatis saat aplikasi start. Server akan berjalan di `http://localhost:8080` (atau sesuai `PORT` di `.env`).

---

## 🔧 Environment Variables

Buat file `.env` di root project dengan variabel berikut:

```env
# Database
PGHOST=localhost
PGPORT=5432
PGUSER=postgres
PGPASSWORD=postgres
PGDATABASE=gocatering

# Server
PORT=8080

# JWT
JWT_SECRET=your_jwt_secret_key
```

| Variable | Deskripsi | Contoh |
|---|---|---|
| `PGHOST` | Host database PostgreSQL | `localhost` |
| `PGPORT` | Port database PostgreSQL | `5432` |
| `PGUSER` | Username database | `postgres` |
| `PGPASSWORD` | Password database | `postgres` |
| `PGDATABASE` | Nama database | `gocatering` |
| `PORT` | Port aplikasi Go dijalankan | `8080` |
| `JWT_SECRET` | Secret key untuk signing JWT token | `your_jwt_secret_key` |

---

## 🧬 Database Migration

Migration dijalankan otomatis setiap aplikasi start, melalui `database.Migrate(db)` yang membaca file SQL pada folder `migrations/`. Pastikan koneksi database pada `.env` sudah benar sebelum menjalankan `go run main.go`.

---

## 🔐 Autentikasi

API ini menggunakan **JWT (JSON Web Token)** untuk autentikasi:

1. User melakukan register (`POST /api/users/register`) atau login (`POST /api/users/login`).
2. Server mengembalikan `token` JWT setelah kredensial berhasil diverifikasi.
3. Token tersebut disertakan pada header `Authorization` untuk mengakses endpoint yang terproteksi:

   ```
   Authorization: Bearer <token>
   ```

4. Middleware JWT akan memvalidasi token dan role user (`admin` / `customer`) sebelum meneruskan request ke handler.

---

## 📚 Dokumentasi API (Swagger)

Dokumentasi interaktif tersedia melalui Swagger UI:

```
https://gocatering-production.up.railway.app/swagger/index.html
```

> ⚠️ **Catatan:** URL di atas adalah placeholder/dummy. Ganti dengan URL Swagger hasil deploy sebenarnya sebelum publikasi.

---

## 📡 Daftar Endpoint

### Auth
| Method | Endpoint | Deskripsi | Akses |
|---|---|---|---|
| POST | `/api/users/register` | Registrasi user baru | Publik |
| POST | `/api/users/login` | Login & ambil token JWT | Publik |

### Category
| Method | Endpoint | Deskripsi | Akses |
|---|---|---|---|
| GET | `/api/categories` | List semua kategori | Semua |
| GET | `/api/categories/:id` | Detail kategori | Semua |
| POST | `/api/categories` | Tambah kategori | Admin |
| PUT | `/api/categories/:id` | Update kategori | Admin |
| DELETE | `/api/categories/:id` | Hapus kategori | Admin |

### Menu Item
| Method | Endpoint | Deskripsi | Akses |
|---|---|---|---|
| GET | `/api/menu-items` | List semua menu | Semua |
| GET | `/api/menu-items/:id` | Detail menu | Semua |
| POST | `/api/menu-items` | Tambah menu | Admin |
| PUT | `/api/menu-items/:id` | Update menu | Admin |
| DELETE | `/api/menu-items/:id` | Hapus menu | Admin |

### Order
| Method | Endpoint | Deskripsi | Akses |
|---|---|---|---|
| POST | `/api/orders` | Buat order baru (+ order items) | Customer |
| GET | `/api/orders` | List order (milik sendiri / semua jika admin) | Customer/Admin |
| GET | `/api/orders/:id` | Detail order + item-nya | Customer/Admin |
| PUT | `/api/orders/:id/status` | Update status order | Admin |

### Payment Method
| Method | Endpoint | Deskripsi | Akses |
|---|---|---|---|
| GET | `/api/payment-methods` | List metode pembayaran | Semua |
| POST | `/api/payment-methods` | Tambah metode pembayaran | Admin |
| PUT | `/api/payment-methods/:id` | Update metode pembayaran | Admin |
| DELETE | `/api/payment-methods/:id` | Hapus metode pembayaran | Admin |

---

## ☁️ Deployment

API sudah ter-deploy dan dapat diakses secara publik di:

```
https://gocatering-production.up.railway.app
```

> ⚠️ **Catatan:** URL di atas adalah placeholder/dummy. Ganti dengan URL Railway hasil deploy sebenarnya sebelum publikasi.

---

## 🗺️ Roadmap

- [x] Autentikasi (register, login, JWT middleware)
- [x] CRUD Kategori & Menu Item
- [x] Order & Order Item dengan kalkulasi otomatis
- [x] CRUD Payment Method
- [x] Deployment ke Railway
- [x] Dokumentasi Swagger
- [ ] Payment gateway asli
- [ ] Notifikasi (email/push)
- [ ] Multi-tenant / multi-cabang katering

---

## 🤝 Kontribusi

Project ini dibuat untuk keperluan pembelajaran (bootcamp). Saran dan masukan tetap terbuka melalui *issue* atau *pull request* di repository ini.

---

## 📄 Lisensi

Didistribusikan di bawah lisensi **MIT**. Lihat file `LICENSE` untuk informasi lebih lanjut.

---

## 📬 Kontak

**Aslam Abdika**
GitHub: [@aslamabdika18](https://github.com/aslamabdika18)
Repository: [gocatering](https://github.com/aslamabdika18/gocatering)