# 🧪 Test Case Modul 2: Validasi Wilayah Berjenjang & Resiliensi Cache

Dokumen ini berisi skenario pengujian untuk manajemen alamat dan mitigasi kegagalan layanan pihak ketiga (EMSifa).

| ID Test | Skenario Uji | Tipe | Langkah Pengujian / Input | Ekspektasi Hasil (Response & DB) |
| :--- | :--- | :--- | :--- | :--- |
| **TC-0201** | Ambil Data Wilayah (Cache Hit) | Positive | `GET /api/provinsi` saat data sudah berada di Cache. | • HTTP 200 OK<br>• Response kembali dengan cepat karena langsung ditarik dari memori tanpa menembak API EMSifa. |
| **TC-0202** | Ambil Data Wilayah (Cache Miss & Populate dengan Jitter) | Positive | `GET /api/provinsi` saat Cache kosong, namun API EMSifa aktif. | • HTTP 200 OK<br>• Data berhasil ditarik dari EMSifa.<br>• Data tersimpan di Cache dengan TTL dasar + Jitter acak. |
| **TC-0203** | Resiliensi Alamat saat API Pihak Ketiga Down | Negative | `POST /api/my-addresses` (buat alamat baru), terjadi Cache Miss dan API EMSifa timeout atau down (> 2 detik). | • HTTP 503 Service Unavailable atau HTTP 400 dengan pesan fallback.<br>• Sistem tidak mengalami panic error. |
