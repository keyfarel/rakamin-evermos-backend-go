# 🔒 05. Keamanan, Retensi Data & Keandalan Operasional

Dokumen ini merinci persyaratan non-fungsional (*Non-Functional Requirements*), strategi keamanan sistem, retensi data audit, pemulihan dari kegagalan sistem (*fail-safe*), serta optimasi infrastruktur agar backend e-commerce kebal terhadap lonjakan beban dan gangguan operasional.

---

## 🗑️ 1. Retensi Data & Soft Delete Terpusat

Dalam sistem e-commerce komersial, penghapusan data secara permanen (`DELETE FROM`) merupakan praktik buruk yang merusak laporan keuangan, mempersulit jejak audit fraud, dan mengacaukan analisis data historis.
-   **Aturan Penghapusan:** Seluruh operasi penghapusan pada entitas utama (Alamat, Toko, Produk, Kategori) **dilarang keras** menggunakan kueri SQL `DELETE` fisik.
-   **Penegakan Soft Delete:** Sistem wajib menggunakan tipe data `gorm.DeletedAt` pada kolom tabel terkait.
-   **Perilaku ORM:** Kueri hapus akan secara otomatis mengupdate kolom `deleted_at` dengan timestamp saat itu. Baris data disembunyikan dari query pembacaan standar, namun data aslinya tetap utuh di basis data untuk kebutuhan audit pembayaran, investigasi kecurangan, atau klaim retur barang.

---

## ⚡ 2. Mekanisme Keandalan Transaksi Database (Fail-Safe)

Untuk mencegah data menggantung akibat kegagalan koneksi DB atau crash aplikasi Go di tengah eksekusi logika bisnis:
1.  Setiap blok transaksi database wajib memiliki penanganan pembatalan otomatis (*Automatic Rollback*).
2.  Setiap pemanggilan `tx := db.Begin()` harus segera diikuti oleh fungsi `defer` penyelamat:
    ```go
    tx := db.Begin()
    defer func() {
        if r := recover(); r != nil {
            tx.Rollback() // Batalkan jika terjadi panic mendadak
            panic(r)
        }
    }()
    ```
3.  Jika transaksi selesai tanpa error, kueri diakhiri dengan `tx.Commit()`. Namun, jika terdapat error di tengah jalan, `tx.Rollback()` dipicu seketika untuk mengembalikan seluruh perubahan ke keadaan semula secara aman.

---

## 🛑 3. Proteksi Kunci Kadaluwarsa & Idempotensi (Anti-Double Click)

Klien API sering kali mengirimkan request checkout transaksi ganda akibat ketidaksabaran pengguna mengklik tombol beli berulang kali (*double click*), atau karena ketidakstabilan sinyal internet. Untuk menanggulangi hal ini, sistem mewajibkan pengiriman header `X-Idempotency-Key` pada endpoint `/api/transactions`:

### 3.1 Alur Pemrosesan Idempotensi
1.  **Request Masuk:** Sistem menerima request checkout dengan header `X-Idempotency-Key: <UUIDv4>`.
2.  **Pemeriksaan & Penguncian (Processing Stage):**
    -   Sistem mencoba menyimpan kunci tersebut ke Redis menggunakan operasi `SetNX` (Set if Not Exists) dengan nilai `"PROCESSING"`.
    -   **Kunci Diberi TTL Singkat Maksimal 10 Detik.** 
    -   Jika penyimpanan gagal (kunci sudah terdaftar), kembalikan respon HTTP 409 Conflict.
3.  **Mitigasi Crash Tengah Jalan:**
    -   Jika aplikasi Go mengalami *crash* mendadak saat menulis ke MySQL, kunci di Redis akan otomatis terhapus dalam waktu 10 detik.
    -   Hal ini menjamin pengguna tidak akan terkunci selamanya dan dapat mencoba kembali setelah server pulih.
4.  **Eksekusi Sukses (Completed Stage):**
    -   Jika kueri database selesai dan commit sukses, perbarui nilai kunci di Redis menjadi `"COMPLETED"` dan perpanjang durasi TTL menjadi **24 jam**.
    -   Semua request dengan kunci yang sama dalam waktu 24 jam berikutnya akan langsung ditolak dan dikembalikan respon sukses transaksi lama tanpa memicu pemotongan stok berulang.

---

## 🔌 4. Optimasi Infrastruktur & Koneksi Database

Lonjakan koneksi tak terbatas dari server aplikasi Go ke basis data MySQL dapat memicu kehabisan memori server (*Out of Memory / OOM*) pada basis data.

### 4.1 DB Connection Pooling Limit
GORM wajib mengonfigurasi parameter *connection pool* dengan batasan fisik yang optimal:
-   `SetMaxOpenConns(100)`: Batas maksimal koneksi database yang terbuka secara bersamaan adalah 100 koneksi.
-   `SetMaxIdleConns(10)`: Batas maksimal koneksi tidak terpakai (idle) yang dipertahankan adalah 10 koneksi.
-   `SetConnMaxLifetime(1 * time.Hour)`: Batas maksimal umur koneksi di dalam pool adalah 1 jam untuk mencegah penumpukan koneksi mati (*stale connections*).

### 4.2 Graceful Shutdown Router
Saat sistem dideploy ulang atau direstart, proses server dilarang dimatikan secara mendadak.
1.  HTTP Router (Gorilla Mux) wajib mengadopsi penangkapan sinyal sistem operasi (`SIGINT`, `SIGTERM`).
2.  Saat menerima sinyal shutdown, server segera berhenti menerima koneksi baru dari luar.
3.  Server menahan pematian proses selama **maksimal 10 detik** (`context.WithTimeout`) untuk memberi kesempatan bagi kueri database transaksional yang sedang berjalan menyelesaikan prosesnya (*Commit/Rollback*) secara bersih.
4.  Setelah semua request aktif selesai diproses, barulah server benar-benar padam tanpa merusak data transaksi yang sedang berjalan.
