# 🧪 Test Case Modul 1: Autentikasi & Registrasi (User & Toko)

Dokumen ini berisi skenario pengujian untuk alur pendaftaran user, login, pembatasan hak akses (RBAC), dan pembuatan entitas Toko.

| ID Test | Skenario Uji | Tipe | Langkah Pengujian / Input | Ekspektasi Hasil (Response & DB) |
| :--- | :--- | :--- | :--- | :--- |
| **TC-0101** | Registrasi User Baru Valid (Auto-Create Toko) | Positive | `POST /register` dengan Email & NoHp yang belum terdaftar. | • HTTP 201 Created<br>• Baris baru terbentuk di tabel `users` dan `tokos` secara transaksional.<br>• `toko.nama` otomatis berisi "Toko " + `user.nama`.<br>• `toko.slug` berisi format slug unik + 4 karakter alfanumerik acak. |
| **TC-0102** | Registrasi dengan Email/NoHp Duplikat | Negative | `POST /register` menggunakan Email atau NoHp yang sudah ada di DB. | • HTTP 400 Bad Request<br>• Transaksi DB di-rollback (tidak ada data parsial yang tersimpan). |
| **TC-0103** | Proteksi Route Admin dari User Biasa | Negative | `POST /api/admin/categories` dengan JWT Token yang memiliki klaim `IsAdmin: false`. | • HTTP 403 Forbidden<br>• Master data kategori tidak berubah. |
