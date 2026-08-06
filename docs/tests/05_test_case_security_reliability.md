# 🧪 Test Case Modul 5: Keandalan Operasional & Kepemilikan Data

Dokumen ini berisi skenario pengujian untuk pengamanan lintas modul, pencegahan klik ganda, dan keandalan sistem saat mengalami kegagalan proses.

| ID Test | Skenario Uji | Tipe | Langkah Pengujian / Input | Ekspektasi Hasil (Response & DB) |
| :--- | :--- | :--- | :--- | :--- |
| **TC-0501** | Anti-Double Click (Idempotency Key) | Positive | Mengirimkan `POST /api/transactions` dengan `X-Idempotency-Key: UUID-A`. Setelah sukses, kirim kembali request yang sama persis dalam jeda 2 detik. | • Request ke-1: HTTP 201 Created.<br>• Request ke-2: Ditolak atau mengembalikan respons aman tanpa memotong stok dua kali. |
| **TC-0502** | Mitigasi Crash Server saat Transaksi | Edge Case | Di tengah eksekusi DB checkout, matikan paksa (kill) aplikasi Go. | • Transaksi database tertunda digulung balik (*Rollback*).<br>• Saat server menyala, stok produk tidak terpotong menggantung. |
| **TC-0503** | Atomic Ownership Guard (Mencegah TOCTOU) | Negative | User A mencoba melakukan `PUT /api/my-products/99` (di mana Produk ID 99 adalah milik Toko B). | • HTTP 403 Forbidden atau 404 Not Found.<br>• Operasi bernilai atomik, tidak terjadi manipulasi data. |
| **TC-0504** | Soft Delete Verification | Positive | Eksekusi `DELETE /api/my-products/12`. | • HTTP 200 OK.<br>• Data hilang dari katalog publik.<br>• Di database, baris tidak terhapus fisik, kolom `deleted_at` terisi timestamp. |
| **TC-0505** | Graceful Shutdown Verification | Edge Case | Jalankan checkout massal, lalu kirim sinyal `SIGTERM` ke aplikasi Go di tengah proses transaksi. | • Server HTTP berhenti menerima request baru.<br>• Koneksi DB menunggu transaksi berjalan selesai sebelum *shutdown* penuh. |
