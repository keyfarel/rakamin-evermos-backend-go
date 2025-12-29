# Rakamin Evermos Virtual Internship - Backend API

Ini adalah repositori resmi untuk tugas akhir Rakamin Academy - Evermos Virtual Internship. Aplikasi ini adalah Backend Service E-Commerce yang dibangun menggunakan **Go (Golang)** dengan penerapan **Clean Architecture**.

Aplikasi ini mencakup fitur lengkap mulai dari Autentikasi, Manajemen Produk, Transaksi, hingga Logistik Wilayah, dengan standar keamanan dan integritas data yang ketat.

## 🚀 Tech Stack

* **Language:** Go (Golang)
* **Database:** MySQL
* **ORM:** GORM
* **Router:** Gorilla Mux
* **Documentation:** Swagger / OpenAPI
* **Testing:** Python (Automated Test Suite)

## 📂 Struktur Project

Project ini menggunakan struktur folder modular (Clean Architecture) untuk memisahkan tanggung jawab antar layer agar kode lebih mudah dipelihara dan diuji.

```text
my-project/
├── app/
│   └── main.go                # Entry point (Main Application)
├── internal/
│   ├── config/                # Konfigurasi Database & Environment
│   ├── entity/                # Database Models (Structs)
│   ├── repository/            # Data Access Layer (Query SQL/GORM)
│   ├── service/               # Business Logic Layer (Use Cases)
│   ├── handler/               # HTTP Controller (Request/Response)
│   ├── middleware/            # Auth Guard (JWT & Admin Check)
│   └── utils/                 # Helpers (JWT, Response, Wilayah Client)
├── tests/
│   └── api_tester.py          # Automated Python Test Suite (20 Cases)
├── docs/                      # Swagger Documentation files
├── uploads/                   # Penyimpanan file gambar produk
├── .env                       # Environment Variables
├── go.mod                     # Go Modules
└── go.sum                     # Checksums
```

## 📋 Fitur & Ketentuan

Aplikasi ini telah memenuhi seluruh Requirements yang ditentukan:

### 1. Authentication & Authorization
* **Register & Login:** Menggunakan JWT (JSON Web Token).
* **Auto-Create Toko:** Saat user melakukan register, toko otomatis dibuat untuk user tersebut.
* **RBAC (Role-Based Access Control):**
    * User biasa hanya bisa mengelola data miliknya sendiri.
    * Manajemen Kategori hanya bisa dilakukan oleh Admin.
* **Validasi Unik:** Email dan No HP tidak boleh duplikat.

### 2. Core Business Logic
* **Manajemen Alamat:** Validasi wilayah (Provinsi s/d Kelurahan) terintegrasi dengan API eksternal (Emsifa).
* **Manajemen Produk:** Mendukung upload foto (Multipart Form) dan operasi CRUD.
* **Transaksi:**
    * Validasi Stok bersifat Atomic untuk mencegah race condition.
    * Pengurangan stok terjadi otomatis saat checkout sukses.

### 3. Data Integrity & Security
* **Log Produk (Snapshot):** Menggunakan tabel `LogProduk` untuk menyimpan harga "saat transaksi terjadi". Ini mencegah perubahan harga pada riwayat transaksi jika harga master produk berubah di masa depan.
* **Ownership Rules:**
    * User tidak bisa mengedit Profil/Toko user lain.
    * User tidak bisa menghapus Alamat user lain.
    * User tidak bisa melihat riwayat Transaksi user lain.

## 🗄️ Database Schema

Skema database dirancang dengan relasi yang kuat untuk menjaga konsistensi data.

### Entity Relationship Diagram (ERD)

```mermaid
erDiagram
    User ||--|| Toko : "Has One (Cascade)"
    User ||--|{ Alamat : "Has Many"
    User ||--|{ Trx : "Has Many"
    
    Toko ||--|{ Produk : "Has Many"
    Toko ||--|{ LogProduk : "Has Many Snapshots"
    
    Category ||--|{ Produk : "Has Many"
    Category ||--|{ LogProduk : "Has Many Snapshots"

    Produk ||--|{ FotoProduk : "Has Many"
    
    Trx ||--|{ DetailTrx : "Has Many"
    
    DetailTrx }|--|| LogProduk : "Links to Snapshot"
```

### Detail Entitas Utama

| Entitas | Deskripsi Field Utama |
| :--- | :--- |
| **User** | UserID, Nama, Email (Unique), NoHp (Unique), IsAdmin |
| **Toko** | TokoID, UserID, NamaToko (Auto-created on Register) |
| **Produk** | ProdukID, TokoID, CategoryID, HargaKonsumen, Stok |
| **LogProduk** | LogProdukID, ProdukID_Asli, HargaKonsumen_Deal, Snapshot_Data |
| **Trx** | TrxID, UserID, AlamatID, HargaTotal, Status |

## ✅ Testing & Verification Results

Aplikasi telah lolos uji 100% menggunakan script otomasi `tests/api_tester.py`. Pengujian mencakup Happy Path (Skenario Sukses) dan Negative Path (Error/Forbidden).

**Laporan Eksekusi Test Terakhir:**

```text
STEP 1: PERSIAPAN & AUTHENTICATION
[PASS] Login Admin Berhasil
[PASS] Login User Berhasil
[INFO] Category ID Ditemukan: 2

STEP 2: EKSEKUSI TEST CASES
[AUTH-001] Register Valid                        ... PASSED (217ms)
[AUTH-002] Register Duplicate                    ... PASSED (6ms)
[AUTH-003] Login Valid                           ... PASSED (173ms)
[AUTH-004] Login Invalid                         ... PASSED (162ms)
[USR-001] Update Profile Sendiri                 ... PASSED (13ms)
[USR-002] Update Profile Orang (Forbidden)       ... PASSED (5ms)
[SHP-001] Edit Toko Sendiri                      ... PASSED (13ms)
[SHP-002] Edit Toko Orang (Forbidden)            ... PASSED (11ms)
[CAT-001] Create Category (Admin)                ... PASSED (10ms)
[CAT-002] Create Category (User)                 ... PASSED (4ms)
[ADDR-001] Add Alamat Valid                      ... PASSED (787ms)
[ADDR-002] Del Alamat Orang (Forbidden)          ... PASSED (780ms)
[ADDR-003] Add Alamat Invalid                    ... PASSED (192ms)
[PROD-001] Upload Product                        ... PASSED (35ms)
[PROD-002] Filter & Pagination                   ... PASSED (20ms)
[PROD-003] Edit Produk Orang (Forbidden)         ... PASSED (8ms)
[PROD-004] Checkout Stok Kurang                  ... PASSED (683ms)
[TRX-001] Checkout Success                       ... PASSED (49ms)
[TRX-002] Price Integrity (Snapshot)             ... PASSED (25ms)
[TRX-003] Intip Trx Orang (Forbidden)            ... PASSED (7ms)

FINAL SUMMARY REPORT
Total Test Cases : 20
Passed           : 20
Failed           : 0
Skipped          : 0
Success Rate     : 100.0%
```

## 🛠️ Cara Menjalankan

### 1. Setup Database
Pastikan MySQL sudah berjalan, lalu buat database baru (misal: `rakamin_db`). Sesuaikan file `.env` di root folder:

```env
DB_USER=root
DB_PASSWORD=password_anda
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=rakamin_db
JWT_SECRET=rahasia_negara
```

### 2. Jalankan Server
Gunakan perintah berikut untuk menjalankan server. Database akan dimigrasikan secara otomatis (Auto-Migrate).

```bash
go run cmd/main.go
```
Server akan berjalan di port `:8080`.

### 3. Akses Dokumentasi API
Buka browser dan akses Swagger UI untuk melihat daftar endpoint dan mencoba API secara langsung:
👉 [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

### 4. Jalankan Testing (Opsional)
Untuk memverifikasi semua fitur secara otomatis:

```bash
python tests/api_tester.py
```

---
**Author:** Peserta Rakamin Virtual Internship