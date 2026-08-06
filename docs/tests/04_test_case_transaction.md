# 🧪 Test Case Modul 4: Checkout Transaksi (Atomic Guard & Concurrency)

Dokumen ini berisi skenario pengujian untuk alur checkout, pembentukan snapshot *log_produk*, dan mitigasi *oversold* (Flash Sale).

| ID Test | Skenario Uji | Tipe | Langkah Pengujian / Input | Ekspektasi Hasil (Response & DB) |
| :--- | :--- | :--- | :--- | :--- |
| **TC-0401** | Checkout Berhasil (Idempotent Snapshot Baru) | Positive | `POST /api/transactions` membeli Produk A yang detailnya belum pernah di-snapshot. | • HTTP 201 Created<br>• Baris baru ditambahkan ke tabel `log_produks`.<br>• `detail_trxs.log_produk_id` merujuk ke baris baru tersebut.<br>• Stok produk di tabel `produks` berkurang secara akurat. |
| **TC-0402** | Checkout Berhasil (Idempotent Snapshot Existing) | Positive | `POST /api/transactions` membeli Produk A yang sudah pernah dibeli sebelumnya dan belum mengalami perubahan. | • HTTP 201 Created<br>• Sistem menggunakan ID log produk yang sudah ada jika memungkinkan, atau log konsisten.<br>• Stok berkurang dengan aman. |
| **TC-0403** | Flash Sale Concurrency (Race Condition Mitigation) | Edge Case | 100 Request simultan melakukan checkout secara bersamaan untuk Produk X yang hanya memiliki sisa stok 5. | • Tepat 5 request mengembalikan HTTP 201/200 OK.<br>• 95 request lainnya mengembalikan error Stok Habis.<br>• Stok akhir di DB wajib tepat angka 0 (Tidak oversold berkat `FOR UPDATE`). |
