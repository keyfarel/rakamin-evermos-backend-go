# Rakamin Evermos: Backend E-Commerce API Service

![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)
![Architecture](https://img.shields.io/badge/Architecture-Clean_Architecture-blue?style=flat)
![Database](https://img.shields.io/badge/Database-MySQL-4479A1?style=flat&logo=mysql)
![Coverage](https://img.shields.io/badge/Tests-100%25_Passing-brightgreen?style=flat)

Backend Service E-Commerce berbasis **Go (Golang)** dengan penerapan **Clean Architecture**, dibangun sebagai tugas akhir Rakamin Academy × Evermos Virtual Internship.

Aplikasi ini mencakup fitur lengkap mulai dari Autentikasi, Manajemen Produk (Multipart Upload), Transaksi Atomik (Row Locking), hingga Logistik Wilayah Indonesia.

---

## Daftar Isi
- [Tech Stack](#tech-stack)
- [Struktur Project](#struktur-project)
- [Fitur & Arsitektur](#fitur--arsitektur)
- [Database Schema (ERD)](#database-schema-erd)
- [Testing](#testing)
- [API Endpoints](#api-endpoints)
- [Cara Menjalankan](#cara-menjalankan)
- [Dokumentasi Lengkap](#dokumentasi-lengkap)

---

## Tech Stack

| Komponen | Teknologi |
| :--- | :--- |
| **Language** | Go 1.25+ |
| **Database** | MySQL (Production), SQLite (In-Memory Testing) |
| **ORM** | Gorm v1.31 |
| **Router** | Gorilla Mux |
| **Auth** | JWT (`golang-jwt/jwt/v4`) + Bcrypt |
| **API Docs** | Swagger UI / OpenAPI 3.0.3 |
| **Testing** | `testify/assert` + `testify/mock` |
| **External API** | [EMSifa Wilayah Indonesia](https://emsifa.github.io/api-wilayah-indonesia/) |

---

## Struktur Project

Penerapan **Clean Architecture** memisahkan *Business Logic* dengan kerangka eksternal.

```text
rakamin-evermos-backend-go/
├── app/
│   └── main.go                     # Entry point + Graceful Shutdown
├── internal/
│   ├── core/                       # Core config, middleware, models, utils
│   └── domain/                     # Business logic (Auth, Catalog, Checkout, Location, Shop)
├── tests/                          # Testing suites (Unit, Integration, Mocks)
├── docs/                           # Dokumentasi (PRD, OpenAPI, Test Cases)
├── uploads/                        # Penyimpanan fisik foto produk
├── .env                            # Environment Variables
└── go.mod                          # Go Modules
```

> [!WARNING]
> **Sacred Domain Rule:** Folder `internal/domain/` TIDAK BOLEH mengandung file test (`_test.go`) atau mock. Seluruh pengujian wajib berada di folder `tests/`.

---

## Fitur & Arsitektur

### Modul 1: Autentikasi & Registrasi
- **Register & Auto-Create Toko**: Dalam satu *Database Transaction*, user dibuat bersamaan dengan entitas Toko otomatis.
- **Login JWT**: Sandi di-hash dengan Bcrypt, token JWT di-generate dengan expiry.
- **RBAC**: Middleware `AdminMiddleware` memproteksi rute `/api/admin/*`.

### Modul 2: Wilayah & Alamat
- **EMSifa Integration**: Fetch data wilayah Indonesia dari API eksternal.
- **Cache Stampede Jitter**: TTL cache di-randomisasi (1-3 jam) untuk mencegah *thundering herd*.
- **Timeout Fallback (2s)**: Proteksi jika layanan eksternal gagal.

### Modul 3: Produk & Kategori
- **Multipart Upload**: Upload foto produk dengan proteksi **Magic Bytes Guard** (JPEG/PNG/WEBP).
- **2MB File Limit**: Pembatasan aman menggunakan `http.MaxBytesReader`.
- **Zero Disk Bloat**: Penghapusan file fisik otomatis saat produk di-*Soft Delete*.

### Modul 4: Transaksi Atomik
- **Row Locking (`FOR UPDATE`)**: Mencegah *overselling* stok pada event trafik tinggi.
- **Idempotent Snapshot (MD5 Hash)**: Data histori transaksi (harga, nama produk) disalin secara efisien ke tabel `LogProduk` untuk menghindari duplikasi snapshot tak perlu.
- **Anti-Double Click**: Proteksi transaksi ganda dengan `X-Idempotency-Key`.

### Modul 5: Security & Reliability
- **Soft Delete Terpusat**: Data di-*Soft Delete* otomatis dengan field `DeletedAt`.
- **Graceful Shutdown**: Tidak ada proses yang terputus mendadak saat server dimatikan.
- **Connection Pooling**: Optimalisasi koneksi database aktif (`MaxOpenConns`, `MaxIdleConns`).
- **Ownership Validation**: Keamanan data user lain (Endpoint diproteksi berbasis ID pemilik).

---

## Database Schema (ERD)

<br>
<img src="docs/images/erd.png" alt="Database ERD" width="100%">
<br>

---

## Testing

Pengujian dilakukan berlapis (Unit & Integration) di folder `tests/` dengan framework `testify`.

<br>
<img src="docs/images/test_case.png" alt="Test Case Coverage" width="100%">
<br>

```bash
# Menjalankan seluruh test secara berurutan (mencegah Out of Memory)
go test -p 1 ./tests/... -v
```

> [!TIP]
> Untuk output log test yang lebih cantik dan rapi (tanpa log internal GORM), Anda bisa menggunakan `gotestsum`:
> ```bash
> # Install gotestsum (cukup 1x)
> go install gotest.tools/gotestsum@latest
>
> # Jalankan test
> gotestsum --format testname -- -p 1 ./tests/...
> ```



---

## API Endpoints

Terdapat **28 Rute modular**. Rute dilindungi middleware menyesuaikan role (Public, User, Admin).

<details>
<summary><b>Lihat Ringkasan Daftar Endpoint</b></summary>

### Public Routes
| Method | Rute | Deskripsi |
| :--- | :--- | :--- |
| `POST` | `/register` | Pendaftaran User & Auto-Create Toko |
| `POST` | `/login` | Mendapatkan JWT Token |
| `GET` | `/categories` | List Kategori |
| `GET` | `/products` | List Produk (Paginasi) |

### Protected Routes (Bearer Token)
| Method | Rute | Deskripsi |
| :--- | :--- | :--- |
| `PUT` | `/api/profile` | Update profil sendiri |
| `PUT` | `/api/my-shop` | Update toko sendiri |
| `POST` | `/api/my-products` | Buat produk baru |
| `GET` | `/api/my-products/{id}`| Detail produk milik sendiri |
| `PUT` | `/api/my-products/{id}`| Edit produk milik sendiri |
| `DELETE`| `/api/my-products/{id}`| Hapus produk milik sendiri |
| `POST` | `/api/transactions` | Checkout (+ `X-Idempotency-Key`) |
| `GET` | `/api/my-transactions` | Lihat history pesanan |
| `POST` | `/api/my-addresses` | Tambah alamat kirim |
| `GET` | `/api/my-addresses` | Lihat list alamat kirim |
*...dan rute PUT/DELETE address lainnya*

### Wilayah API (EMSifa Integration)
| Method | Rute | Deskripsi |
| :--- | :--- | :--- |
| `GET` | `/api/provinsi` | List Provinsi |
| `GET` | `/api/kota/{prov_id}` | List Kota |
| `GET` | `/api/kecamatan/{kota_id}`| List Kecamatan |
| `GET` | `/api/kelurahan/{kec_id}`| List Kelurahan |

### Admin Routes
| Method | Rute | Deskripsi |
| :--- | :--- | :--- |
| `POST` | `/api/admin/categories` | Tambah kategori (Admin only) |
| `PUT` | `/api/admin/categories/{id}`| Edit kategori |
| `DELETE`| `/api/admin/categories/{id}`| Hapus kategori |

</details>

---

## Cara Menjalankan

### 1. Setup Database
Pastikan MySQL service aktif. Buat file `.env` di root folder:
```env
DB_DSN=root:password@tcp(127.0.0.1:3306)/rakamin_db?charset=utf8mb4&parseTime=True&loc=Local
JWT_SECRET=rahasia_negara
```

### 2. Jalankan Server
```bash
go run app/main.go
```
*Server akan berjalan di port `:8080` dengan Graceful Shutdown aktif.*

### 3. Eksplorasi API lewat Swagger UI

<br>
<img src="docs/images/swagger.png" alt="Swagger UI" width="100%">
<br>

Buka browser:
👉 **[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)**
1. Lakukan request ke endpoint `/login` via CURL atau Postman untuk mendapatkan token.
2. Klik tombol **Authorize** di pojok kanan atas Swagger UI.
3. Paste token Anda dengan format: `Bearer {TOKEN}`.
4. Nikmati interaksi API yang mulus langsung dari browser!

---

## Dokumentasi Lengkap

| Kumpulan Dokumen | Letak Folder |
| :--- | :--- |
| **Product Requirement Document (PRD)** | `docs/prd/` |
| **OpenAPI 3.0 (YAML)** | `docs/openapi/` |
| **AI Rules & Checklist Kriteria** | `docs/rules/` |
| **Inventaris Skenario Test Case** | `docs/tests/` |

---

## Author

**Key Firdausi Alfarel**
- GitHub: [@keyfarel](https://github.com/keyfarel)
- LinkedIn: [Key Firdausi Alfarel](https://www.linkedin.com/in/key-firdausi-alfarel-566616290)

*Project ini dikembangkan sebagai bagian dari tugas akhir (Final Task) Rakamin Academy × Evermos Backend Virtual Internship.*