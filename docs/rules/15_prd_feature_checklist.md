# ✅ PRD Feature Implementation Checklist

Dokumen ini adalah rekapitulasi progres (*Checklist*) dari seluruh fitur tingkat arsitektural dan non-fungsional yang telah dipersyaratkan di dalam *Product Requirement Document* (PRD).

Tujuannya agar kita tidak lupa atau tersesat (*tracking progress*) mengenai apa saja yang sudah berhasil di-*coding* dan apa yang masih kurang.

---

## 🔑 Modul 1: Autentikasi & Registrasi
- [x] **[AUTH-001] Pendaftaran & Auto-Create Toko:** Terintegrasi dalam 1 *Database Transaction*.
- [x] **[AUTH-002] Duplikasi Email/NoHp:** Validasi dan *error message* di- *handle* bersih (HTTP 400).
- [x] **[AUTH-003] Login & JWT:** *Hashing* sandi dengan Bcrypt dan *generate* Token JWT.
- [x] **[USR-002] Proteksi Kepemilikan (Ownership):** Fitur pencegahan ubah/hapus entitas (Profil & Toko) milik pengguna lain secara sepihak.
- [x] **RBAC Admin:** Implementasi *Admin Middleware* untuk proteksi rute `/api/admin`.

## 🗺️ Modul 2: Validasi Wilayah (EMSifa)
- [x] **[ADDR-001] Validasi Rantai Alamat:** Verifikasi integrasi ID (Provinsi -> Kota -> Kecamatan -> Kelurahan).
- [x] **[WIL-02] Cache Stampede Jitter:** `sync.Map` dengan TTL acak (1-3 jam tambahan) dan *timeout fallback* 2 detik untuk panggilan eksternal.
- [x] **Alamat CRUD:** Manajemen penambahan, pembaharuan, dan pengambilan detail wilayah dengan teks lengkap.

## 📦 Modul 3: Manajemen Produk & File
- [x] **[PROD-01] Multipart Upload & JSON:** *Endpoint* pengunggahan gambar dan metadata secara bersamaan.
- [x] **[PROD-02] Cursor Pagination:** Optimasi kueri `GET /products` untuk daftar produk masal.
- [x] **[PROD-03] Upload File Guard (Security):** Perlindungan RAM `http.MaxBytesReader` (2MB/berkas) dan verifikasi *Magic Bytes* (512 bytes pertama untuk deteksi asli JPEG/PNG/WEBP).
- [x] **[PROD-04] Zero Disk Bloat:** Eksekusi pembersihan file fisik sampah via `os.Remove` saat produk mengalami *Soft Delete*.

## 🛒 Modul 4: Checkout & Transaksi
- [x] **[TRX-01] Atomic Checkout:** Perhitungan diskon dan total dalam transaksi.
- [x] **[TRX-04] Flash Sale Concurrency Lock:** Implementasi Row Locking di GORM `clause.Locking{Strength: "UPDATE"}` untuk mencegah stok minus (*Overselling*).
- [x] **[TRX-02] Idempotent Snapshot Hash:** Menyimpan log historis harga produk via kalkulasi *MD5 Hash* yang menghemat *storage* DB.
- [x] **[TRX-03] Idempotency Key (Anti-Double Click):** Pencegahan lonjakan request ganda (`X-Idempotency-Key`) dengan status `PROCESSING` (10 detik) dan `COMPLETED` (24 Jam).

## 🛡️ Modul 5: Security & Reliability (Infrastruktur)
- [x] **Soft Delete Terpusat:** Penegakan `gorm.DeletedAt` agar tidak ada riwayat finansial yang lenyap dari sistem.
- [x] **DB Fail-Safe Rollback:** Struktur `defer tx.Rollback()` terpasang di lapisan `Service`.
- [x] **Connection Pooling:** Standarisasi GORM `MaxOpenConns(100)` dan `MaxIdleConns(10)`.
- [x] **[SYS-01] Graceful Shutdown:** Pematian server HTTP secara elegan menggunakan tangkapan sinyal OS (SIGINT/SIGTERM) dengan jeda tunggu 10 detik agar *Request* tidak putus di tengah jalan.
