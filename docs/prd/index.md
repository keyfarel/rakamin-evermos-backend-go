# 📋 06. PRODUCT REQUIREMENT DOCUMENT (PRD) INDEX

**Nama Proyek:** Backend E-Commerce API Service (Rakamin Evermos Virtual Internship)  
**Tim Pengembang:** Go Backend Engineering Team  
**Status Dokumen:** Versi 4.0 (Ultimate Production-Ready Specification)  
**Tanggal:** 22 Mei 2026  
**Target Platform:** Cloud Infrastructure, MySQL Database, GORM v2, Redis Cache, RESTful API Gateway

---

## 🚀 1. Latar Belakang & Objective

### 1.1 Ringkasan Eksekutif
Sistem ini adalah layanan backend e-commerce monolitik berbasis Go (Golang) yang dirancang untuk menangani transaksi jual-beli skala enterprise. Fokus utama sistem ini mencakup pencegahan *race condition* secara atomik, optimasi database (*idempotent snapshotting* & *cursor pagination*), mitigasi *cache stampede*, perlindungan infrastruktur terhadap lonjakan koneksi, dan auditabilitas data historis tanpa hambatan.

### 1.2 Tujuan Utama (Objectives)
*   **Integritas Transaksi Maksimal:** Menjamin sistem kebal dari skenario *oversold* meskipun dihantam lonjakan *traffic* (Flash Sale).
*   **Efisiensi Database (O(1) Complexity):** Memangkas beban *scanning* baris menggunakan eksekusi Cursor-based Pagination dan Hash Matching.
*   **Zero-Downtime Dependency:** Mengamankan API pihak ketiga (EMSifa) menggunakan algoritma Cache Expiry Jitter.
*   **Keamanan Infrastruktur & Memori:** Proteksi terhadap ancaman RAM Exhaustion via Multipart Guard, kebocoran koneksi (Connection Pool Exhaustion), dan interupsi TOCTOU.

---

## 👥 2. Managerial & Execution Plan (RACI Matrix)
*   **Project Manager / System Architect:** Bertanggung jawab (*Accountable*) mendesain Hash Formula `LogProduk`, Cursor Pagination, standarisasi Soft Delete, dan parameter Graceful Shutdown.
*   **Backend Engineer (Handler & Middleware):** Bertanggung jawab (*Responsible*) memvalidasi Magic Bytes unggahan, melimitasi ukuran HTTP I/O, serta mengelola intersepsi Idempotency Key di Redis dengan proteksi TTL dinamis.
*   **Core Logic Engineer (Service Layer):** Bertanggung jawab (*Responsible*) atas orkestrasi bisnis, logika Cache Expiry Jitter wilayah EMSifa, dan pembentukan string enkripsi Hash Matching.
*   **Data Access Engineer (Repository Layer):** Bertanggung jawab (*Responsible*) mengeksekusi operasi DB atomik, mengelola Row Locking transaksional (`FOR UPDATE`), mengatur batasan Connection Pool, dan penegakan fitur Soft Delete.

---

## 📂 3. Skema Data & Relasi Database (ERD)

```mermaid
erDiagram
    User ||--|| Toko : "Has One (Auto-Create)"
    User ||--|{ Alamat : "Has Many"
    User ||--|{ Trx : "Has Many"
    
    Toko ||--|{ Produk : "Has Many"
    
    Category ||--|{ Produk : "Has Many"

    Produk ||--|{ FotoProduk : "Has Many"
    Produk ||--o{ LogProduk : "Soft Link (Reverse Mapping)"
    
    Trx ||--|{ DetailTrx : "Has Many"
    
    DetailTrx }|--|| LogProduk : "Links to Snapshot"
```

### Entitas Kritis: LogProduk (Snapshot Data Historis)
```go
type LogProduk struct {
    ID             uint           gorm:"primaryKey"
    ProductID      uint           gorm:"index" // Soft-Link ID Produk Asal
    DataHash       string         gorm:"uniqueIndex;size:32" // Rumus: MD5(ProductID + NamaProduk + HargaKonsumen + DeskripsiTeks)
    NamaProduk     string
    HargaKonsumen  int
    HargaReseller  int
    DeskripsiTeks  string
    DeletedAt      gorm.DeletedAt gorm:"index" // Implementasi Soft Delete Terpusat
}
```
> **Key insight:** Integrasi `ProductID` ke dalam rumus `DataHash` memastikan produk bernama sama dari dos toko berbeda tidak saling menimpa ID Snapshot, menjaga kemurnian jejak audit finansial per toko.

---

## 🗺️ 4. Indeks & Daftar Modul Fungsional (Nomor Urut)

Silakan telusuri dokumentasi teknis mendalam per modul melalui tautan nomor urut di bawah ini:

1.  👉 **[01_auth.md](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/01_auth.md)** — Modul 1: Autentikasi, Registrasi (User & Toko), dan RBAC.
2.  👉 **[02_wilayah.md](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/02_wilayah.md)** — Modul 2: Manajemen Alamat, Validasi Wilayah Berjenjang EMSifa, dan Caching Jitter.
3.  👉 **[03_product.md](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/03_product.md)** — Modul 3: Manajemen Produk (Multipart), File Bound Limit, Magic Bytes MIME check, dan Disk Space Cleanup.
4.  👉 **[04_transaction.md](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/04_transaction.md)** — Modul 4: Checkout Belanja, Row Locking (`FOR UPDATE`), Isolasi Transaksi DB (<50ms), dan Idempotent Hash Snapshotting.
5.  👉 **[05_security_reliability.md](file:///c:/Users/AXIOO/Documents/rakamin-evermos-backend-go/docs/prd/05_security_reliability.md)** — Modul 5: Soft Delete, DB Transaction Fail-Safe, Idempotency Redis Lock, Connection Pool limits, dan HTTP Graceful Shutdown.
