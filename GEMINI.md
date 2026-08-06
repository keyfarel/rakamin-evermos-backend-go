# 📋 Product Requirement Document (PRD)

Dokumen Kebutuhan Produk (PRD) untuk proyek **Backend E-Commerce API Service** kini telah dipecah secara modular demi keterbacaan, kemudahan pemeliharaan, dan skalabilitas dokumentasi.

Seluruh file diurutkan menggunakan nomor urut agar memudahkan navigasi, dengan **Indeks Utama** diletakkan di bagian paling bawah.

Silakan akses modul spesifik dan indeks PRD melalui tautan terstruktur di bawah ini:

---

### 🔑 Modul-Modul Fungsional (Nomor Urut)

1.  👉 **[01_auth.md (Modul 1: Autentikasi & Registrasi)](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/01_auth.md)**
    *   *Alur pendaftaran user, login, token JWT, Auto-Create Toko, dan spesifikasi RBAC.*
2.  👉 **[02_wilayah.md (Modul 2: Validasi Wilayah & Caching)](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/02_wilayah.md)**
    *   *Manajemen alamat, rantai validasi wilayah berjenjang EMSifa, mitigasi Cache Stampede dengan Randomized Jitter, dan Circuit Breaker Fallback.*
3.  👉 **[03_product.md (Modul 3: Manajemen Inventaris & Produk)](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/03_product.md)**
    *   *Pengelolaan produk (Multipart Form-Data), validasi keamanan berkas (Memory Limit & Magic Bytes MIME check), dan pencegahan kebocoran penyimpanan disk (Zero Disk Bloat).*
4.  👉 **[04_transaction.md (Modul 4: Checkout Transaksi & Atomic Guard)](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/04_transaction.md)**
    *   *Logika transaksi belanja, row locking (`FOR UPDATE`), strict isolation, dan snapshot harga idempotent via Hash Matching.*
5.  👉 **[05_security_reliability.md (Modul 5: Keamanan, Retensi & Keandalan)](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/05_security_reliability.md)**
    *   *Kebijakan Soft Delete terpusat, mekanisme DB Transaction Fail-Safe, proteksi stale lock Redis, standardisasi kueri, limitasi Connection Pool GORM, dan penanganan Graceful Shutdown HTTP Router.*

---

### 🗂️ Indeks & Dokumen Utama (Paling Bawah)

6.  👉 **[06_index.md (Index Utama PRD)](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/06_index.md)**
    *   *Latar Belakang, Objectives, RACI Matrix, ERD, dan Ringkasan Modul Terintegrasi.*
7.  👉 **[06_test_case_index.md (Index Test Cases)](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/tests/06_test_case_index.md)**
    *   *Daftar skenario pengujian komprehensif (Positive, Negative, Edge Case) untuk semua modul.*
