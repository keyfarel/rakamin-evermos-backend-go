# 03 - Database, Transaksi & Keandalan (Fail-Safe)

1. **Aturan Transaksi (Atomicity & Fail-Safe):**
   Setiap operasi krusial yang melibatkan mutasi data (terutama transaksi/checkout) WAJIB menggunakan transaksi database.
   ```go
   tx := db.Begin()
   defer func() {
       if r := recover(); r != nil {
           tx.Rollback()
           panic(r)
       }
   }()
   ```
2. **Pencegahan Oversold (Row Locking):**
   Gunakan penguncian baris (`FOR UPDATE`) di dalam transaksi saat memvalidasi dan memotong stok produk.
   ```go
   tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", productID).First(&product)
   ```
3. **Soft Delete Wajib:**
   Semua entitas utama wajib menggunakan `gorm.DeletedAt`. Penghapusan fisik (`DELETE`) dilarang keras untuk kebutuhan audit historis.
4. **Optimasi Connection Pool:**
   Saat inisialisasi koneksi GORM, WAJIB mendefinisikan batasan pool:
   - `SetMaxOpenConns(100)`
   - `SetMaxIdleConns(10)`
   - `SetConnMaxLifetime(1 * time.Hour)`
