# GoCatering
# 🍱 Catering Management REST API

REST API untuk pengelolaan bisnis katering — mulai dari manajemen kategori & menu, autentikasi pengguna, hingga proses pemesanan oleh pelanggan. Dibangun dengan Go (Gin) dan PostgreSQL, dengan struktur modular per domain menggunakan pola handler → usecase → repository.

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
- [Autentikasi & Otorisasi](#-autentikasi--otorisasi)
- [Daftar Endpoint](#-daftar-endpoint)
- [Deployment](#-deployment)
- [Roadmap](#-roadmap)
- [Kontribusi](#-kontribusi)
- [Lisensi](#-lisensi)
- [Kontak](#-kontak)

---

## 📖 Tentang Project

**GoCatering** adalah REST API untuk membantu operasional bisnis katering melalui API yang dapat digunakan oleh client web/mobile.

Sistem saat ini memiliki dua role utama:

| Role | Deskripsi | Hak Akses |
|---|---|---|
| **Admin** | Pengelola katering | Kelola kategori, menu, payment method, melihat semua order, dan memperbarui status order |
| **Customer** | Pelanggan | Register, login, melihat data publik, membuat order, dan melihat order miliknya sendiri |

User yang melakukan registrasi publik selalu dibuat sebagai `customer`. Role `admin` tidak dapat dipilih dari request register.

---

## ✨ Fitur

- 🔐 Register & login menggunakan JWT
- 🛡️ Authorization berdasarkan role (`admin` / `customer`)
- 👤 Admin bootstrap melalui environment variables
- 🗂️ CRUD kategori
- 🍽️ CRUD menu
- 🧾 Order & order item dengan perhitungan subtotal dan total otomatis
- 📦 Validasi dan pengurangan stock saat membuat order
- 🔒 Customer hanya dapat melihat order miliknya sendiri
- 💳 CRUD payment method
- 🗄️ Database migration otomatis saat aplikasi start
- 📄 Response API dalam format JSON dengan penanganan error
- 🧱 Struktur modular handler → usecase → repository

---

## 🛠️ Tech Stack

| Komponen | Pilihan |
|---|---|
| Bahasa | Go `1.26.3` |
| Framework | [Gin](https://github.com/gin-gonic/gin) |
| Database | PostgreSQL |
| DB Driver | `database/sql` + [`lib/pq`](https://github.com/lib/pq) |
| Env Loader | [`godotenv`](https://github.com/joho/godotenv) |
| Validation | [`go-playground/validator`](https://github.com/go-playground/validator) |
| Authentication | [`golang-jwt/jwt`](https://github.com/golang-jwt/jwt) |
| Password Hashing | `golang.org/x/crypto/bcrypt` |
| Migration | `rubenv/sql-migrate` |
| Deployment | Railway |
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
        timestamptz created_at
        timestamptz updated_at
    }

    CATEGORIES {
        int id PK
        string name
        string description
        timestamptz created_at
        timestamptz updated_at
    }

    MENU_ITEMS {
        int id PK
        int category_id FK
        string name
        string description
        bigint price
        int stock
        timestamptz created_at
        timestamptz updated_at
    }

    ORDERS {
        int id PK
        int user_id FK
        date order_date
        string status
        bigint total_price
        timestamptz created_at
        timestamptz updated_at
    }

    ORDER_ITEMS {
        int id PK
        int order_id FK
        int menu_item_id FK
        int qty
        bigint subtotal
        timestamptz created_at
        timestamptz updated_at
    }

    PAYMENT_METHODS {
        int id PK
        string name
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }
```

> `payment_methods` merupakan tabel master data yang sengaja tidak berelasi ke tabel lain.

### Relasi

- `users` 1—N `orders`
- `categories` 1—N `menu_items`
- `orders` 1—N `order_items`
- `menu_items` 1—N `order_items`

### Catatan Harga

Field harga menggunakan `BIGINT` di PostgreSQL dan `int64` di Go.

Contoh:

```text
10500 = Rp10.500
```

Pendekatan ini menyimpan nominal Rupiah sebagai bilangan bulat sehingga tidak menggunakan floating-point untuk nilai uang.

---

## 📁 Struktur Folder

```text
gocatering/
├── main.go
├── config/
│   └── config.go
├── database/
│   ├── migrate.go
│   ├── postgres.go
│   ├── seed/
│   │   └── admin.go
│   └── sql_migrations/
│       └── 001_create_tables.sql
├── middleware/
│   └── auth.go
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
├── docker-compose.yml
├── go.mod
├── go.sum
├── .env.example
├── LICENSE
└── README.md
```

Setiap modul bertanggung jawab terhadap domainnya sendiri dan mendaftarkan route melalui `route.go`.

---

## 🚀 Instalasi & Menjalankan Secara Lokal

### Prasyarat

- [Go](https://go.dev/dl/) versi `1.26.3` atau lebih baru
- [PostgreSQL](https://www.postgresql.org/download/) atau Docker
- [Git](https://git-scm.com/)

### Langkah-langkah

1. **Clone repository**

```bash
git clone git@github.com:aslamabdika18/gocatering.git
cd gocatering
```

2. **Salin environment file**

```bash
cp .env.example .env
```

3. **Sesuaikan `.env`**

Isi koneksi PostgreSQL dan `JWT_SECRET`. Jika ingin membuat admin secara otomatis saat startup, isi juga `ADMIN_NAME`, `ADMIN_EMAIL`, dan `ADMIN_PASSWORD`.

4. **Jalankan PostgreSQL**

Jika menggunakan Docker:

```bash
docker compose up -d
```

5. **Install dependency**

```bash
go mod tidy
```

6. **Jalankan aplikasi**

Untuk development:

```bash
GIN_MODE=debug go run main.go
```

Untuk production:

```bash
GIN_MODE=release go run main.go
```

Aplikasi membaca `GIN_MODE` dari environment. Saat nilainya `release`, aplikasi mengaktifkan `gin.ReleaseMode`.

Migration akan dijalankan otomatis saat aplikasi start.

Default server:

```text
http://localhost:8080
```

atau mengikuti nilai `PORT`.

---

## 🔧 Environment Variables

Buat file `.env` di root project.

```env
# PostgreSQL
PGHOST=localhost
PGPORT=5432
PGUSER=gocatering
PGPASSWORD=gocatering
PGDATABASE=gocatering

# Application
PORT=8080
GIN_MODE=debug

# JWT
JWT_SECRET=

# Admin Bootstrap
ADMIN_NAME=
ADMIN_EMAIL=
ADMIN_PASSWORD=
```

| Variable | Deskripsi | Wajib |
|---|---|---|
| `PGHOST` | Host PostgreSQL | Ya |
| `PGPORT` | Port PostgreSQL | Ya |
| `PGUSER` | Username PostgreSQL | Ya |
| `PGPASSWORD` | Password PostgreSQL | Ya |
| `PGDATABASE` | Nama database | Ya |
| `PORT` | Port aplikasi | Ya |
| `GIN_MODE` | Mode Gin, misalnya `debug` atau `release` | Tidak |
| `JWT_SECRET` | Secret untuk signing dan validasi JWT | **Ya** |
| `ADMIN_NAME` | Nama admin bootstrap | Opsional* |
| `ADMIN_EMAIL` | Email admin bootstrap | Opsional* |
| `ADMIN_PASSWORD` | Password admin bootstrap | Opsional* |

> `*` Ketiga variable admin harus diisi bersama-sama. Jika semuanya kosong, admin bootstrap dilewati. Jika hanya sebagian yang diisi, aplikasi akan gagal melakukan bootstrap admin.

### JWT Secret

`JWT_SECRET` dibuat dan disimpan oleh operator/developer aplikasi, bukan oleh user.

Gunakan secret random yang kuat, misalnya generate dengan:

```bash
openssl rand -base64 64
```

Jangan commit `.env` atau credential production ke repository.

---

## 🧬 Database Migration

Migration dijalankan otomatis saat aplikasi start melalui:

```go
database.Migrate(db)
```

File migration berada di:

```text
database/sql_migrations/
```

Migration saat ini membuat tabel:

- `users`
- `categories`
- `menu_items`
- `orders`
- `order_items`
- `payment_methods`

---

## 🔐 Autentikasi & Otorisasi

API menggunakan JWT untuk authentication dan role-based authorization.

### Register

```http
POST /api/users/register
```

User yang melakukan register publik selalu mendapatkan role:

```text
customer
```

Client tidak dapat menentukan role admin melalui request.

### Login

```http
POST /api/users/login
```

Setelah login berhasil, server mengembalikan JWT.

Gunakan token pada request protected:

```http
Authorization: Bearer <token>
```

Middleware akan:

1. Memeriksa Authorization header.
2. Memvalidasi format Bearer token.
3. Memvalidasi signature JWT.
4. Memvalidasi token.
5. Mengambil `user_id` dan `role` dari claims.
6. Meneruskan informasi authentication ke handler.

### Authorization

Role yang tersedia:

```text
admin
customer
```

Contoh:

- Customer dapat membuat order.
- Customer hanya dapat melihat order miliknya sendiri.
- Admin dapat melihat semua order.
- Admin dapat mengelola category, menu, dan payment method.
- Admin dapat memperbarui status order.

### Admin Bootstrap

Admin pertama dapat dibuat melalui environment variables:

```env
ADMIN_NAME=Administrator
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=your-strong-password
```

Saat aplikasi start:

```text
migration
   ↓
admin bootstrap
   ↓
server
```

Jika email admin sudah ada, bootstrap tidak membuat akun baru.

Admin bootstrap tidak tersedia sebagai endpoint publik.

---

## 📡 Daftar Endpoint

### Auth

| Method | Endpoint | Deskripsi | Akses |
|---|---|---|---|
| POST | `/api/users/register` | Registrasi customer baru | Publik |
| POST | `/api/users/login` | Login & mendapatkan JWT | Publik |

### Category

| Method | Endpoint | Deskripsi | Akses |
|---|---|---|---|
| GET | `/api/categories` | List semua kategori | Publik |
| GET | `/api/categories/:id` | Detail kategori | Publik |
| POST | `/api/categories` | Tambah kategori | Admin |
| PATCH | `/api/categories/:id` | Update sebagian data kategori | Admin |
| DELETE | `/api/categories/:id` | Hapus kategori | Admin |

### Menu

| Method | Endpoint | Deskripsi | Akses |
|---|---|---|---|
| GET | `/api/menus` | List semua menu | Publik |
| GET | `/api/menus/:id` | Detail menu | Publik |
| POST | `/api/menus` | Tambah menu | Admin |
| PATCH | `/api/menus/:id` | Update sebagian data menu | Admin |
| DELETE | `/api/menus/:id` | Hapus menu | Admin |

### Order

| Method | Endpoint | Deskripsi | Akses |
|---|---|---|---|
| POST | `/api/orders` | Membuat order baru + order items | Customer |
| GET | `/api/orders` | List order milik sendiri / semua jika admin | Customer/Admin |
| GET | `/api/orders/:id` | Detail order + items | Customer/Admin |
| PATCH | `/api/orders/:id/status` | Update status order | Admin |

`user_id` untuk customer berasal dari JWT, bukan dari request body.

### Route Protection

Route dibagi menjadi dua kelompok:

- **Public**: dapat diakses tanpa JWT, misalnya GET category/menu/payment method dan register/login.
- **Protected**: membutuhkan `Authorization: Bearer <token>`.
- Endpoint tertentu di dalam protected routes dibatasi lagi berdasarkan role.

### Payment Method

| Method | Endpoint | Deskripsi | Akses |
|---|---|---|---|
| GET | `/api/payment-methods` | List payment method | Publik |
| GET | `/api/payment-methods/:id` | Detail payment method | Publik |
| POST | `/api/payment-methods` | Tambah payment method | Admin |
| PATCH | `/api/payment-methods/:id` | Update sebagian data payment method | Admin |
| DELETE | `/api/payment-methods/:id` | Hapus payment method | Admin |

---

## 📚 Dokumentasi API (Swagger)

Dokumentasi interaktif API tersedia melalui Swagger UI:

```text
https://gocatering-production.up.railway.app/swagger/index.html
```

Swagger mendokumentasikan endpoint authentication, category, menu, order, dan payment method, termasuk kebutuhan authorization menggunakan JWT.

Untuk endpoint protected, gunakan:

```text
Authorization: Bearer <token>
```

---

## ☁️ Deployment

GoCatering telah di-deploy ke Railway dan dapat diakses secara publik:

```text
https://gocatering-production.up.railway.app
```

Health check:

```text
GET https://gocatering-production.up.railway.app/health
```

Swagger:

```text
https://gocatering-production.up.railway.app/swagger/index.html
```

### Production Environment

Environment production dikonfigurasi melalui Railway Variables.

Minimal variable yang diperlukan:

```text
PGHOST
PGPORT
PGUSER
PGPASSWORD
PGDATABASE
PORT
GIN_MODE=release
JWT_SECRET
```

Untuk membuat admin pertama kali:

```text
ADMIN_NAME
ADMIN_EMAIL
ADMIN_PASSWORD
```

Migration dan admin bootstrap dijalankan otomatis ketika aplikasi start.

> `JWT_SECRET`, password database, dan password admin production tidak disimpan di repository.

---

---

## 🗺️ Roadmap

- [x] Application configuration
- [x] PostgreSQL connection
- [x] Database migration
- [x] CRUD Category
- [x] CRUD Menu
- [x] Order & Order Item
- [x] Stock validation & transaction
- [x] Register & Login
- [x] JWT authentication
- [x] Role-based authorization
- [x] Order ownership
- [x] CRUD Payment Method
- [x] Admin bootstrap
- [x] End-to-end API testing
- [x] Deployment ke Railway
- [x] Swagger / OpenAPI documentation
- [ ] Payment gateway asli
- [ ] Notifikasi email/push
- [ ] Multi-tenant / multi-cabang katering

---

## 🤝 Kontribusi

Project ini dibuat untuk keperluan pembelajaran dan portfolio. Saran dan masukan dapat disampaikan melalui issue atau pull request.

---

## 📄 Lisensi

Didistribusikan di bawah lisensi **MIT**. Lihat file `LICENSE` untuk informasi lebih lanjut.

---

## 📬 Kontak

**Aslam Abdika**

GitHub: [@aslamabdika18](https://github.com/aslamabdika18)

Repository: [gocatering](https://github.com/aslamabdika18/gocatering)
