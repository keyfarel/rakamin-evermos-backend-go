# 04 - Keamanan, Idempotensi & Upload File

1. **Kunci Idempotensi (Anti-Double Click):**
   Endpoint checkout `/api/transactions` wajib menerima `X-Idempotency-Key` dan menguncinya di Redis (`SetNX`).
   - Fase Processing: TTL 10 detik (auto-release jika crash).
   - Fase Selesai: Set status "COMPLETED" dengan TTL 24 jam.
2. **Perlindungan Memori (RAM Exhaustion):**
   Semua handler yang menerima form-data/unggahan file WAJIB membatasi ukuran request menggunakan `http.MaxBytesReader` (maks 2MB).
3. **Validasi File via Magic Bytes:**
   Validasi MIME type dilarang hanya mengecek ekstensi dari sisi user. Wajib membaca header file (512 bytes pertama) dan menggunakan `http.DetectContentType` untuk memastikan format benar (`image/jpeg`, `image/png`).
4. **Zero Disk Bloat (Clean Up):**
   Jika file produk di-update/dihapus, file gambar lama yang tersimpan di lokal (misal: `/uploads`) harus dihapus secara asinkron dari disk.
5. **Graceful Shutdown:**
   Gorilla Mux server harus dikonfigurasi untuk menangkap sinyal `SIGINT/SIGTERM` dari OS. Gunakan `context.WithTimeout` (10 detik) untuk mengizinkan *in-flight requests* selesai (*Commit/Rollback*) sebelum server benar-benar mati.
