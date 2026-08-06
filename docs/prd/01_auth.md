# 🔑 01. Modul 1: Autentikasi & Registrasi (User & Toko)

## 📌 1. Deskripsi Modul
Modul ini menangani pendaftaran pengguna baru, masuk log (*login*), otorisasi berbasis token JWT, pembatasan hak akses (*Role-Based Access Control / RBAC*), dan pembuatan otomatis entitas Toko saat pengguna terdaftar.

---

## 🛠️ 2. Functional Requirements & Endpoints

### 2.1 Pendaftaran Pengguna (`POST /register`)
*   **Akses:** Publik (Tanpa Otentikasi)
*   **Tujuan:** Mendaftarkan pengguna baru ke dalam sistem dan secara otomatis menginisialisasi Toko default untuk pengguna tersebut dalam satu transaksi database yang atomik.
*   **Struktur Request Body (JSON):**
    ```json
    {
      "nama": "Budi Santoso",
      "email": "budi@example.com",
      "kata_sandi": "password123",
      "no_hp": "081234567890",
      "tgl_lahir": "1995-05-22T00:00:00Z",
      "jenis_kelamin": "Laki-laki",
      "tentang": "Saya seorang pengusaha retail.",
      "pekerjaan": "Wiraswasta",
      "id_provinsi": "32",
      "id_kota": "3273"
    }
    ```
*   **Aturan Bisnis & Validasi:**
    1.  **Validasi Wajib:** Field `Nama`, `Email`, `KataSandi`, dan `NoHp` tidak boleh kosong.
    2.  **Validasi Keunikan:** `Email` dan `NoHp` harus unik di tingkat database. Jika sudah terdaftar, kembalikan respon HTTP 400 Bad Request dengan pesan yang informatif (tidak boleh melempar error MySQL mentah).
    3.  **Hashing Kata Sandi:** Sandi wajib di-hash menggunakan algoritma `bcrypt` dengan cost aman sebelum disimpan ke database.
    4.  **Auto-Create Toko:** Jika pendaftaran sukses, sistem wajib membuat baris data di tabel `Toko` dengan relasi 1-to-1 ke `User.ID`.
        -   **Format Nama Toko Default:** `"Toko " + user.Nama`
        -   **Slug URL Toko:** Karakter acak sepanjang 4 digit untuk menghindari duplikasi (*unique constraints*) dan menjaga privasi ID toko.
    5.  **Perlindungan Privilege:** Status `IsAdmin` default untuk user baru wajib diset ke `false` untuk mencegah eskalasi hak akses ilegal.

---

### 2.2 Masuk Log Pengguna (`POST /login`)
*   **Akses:** Publik (Tanpa Otentikasi)
*   **Tujuan:** Memvalidasi kredensial pengguna dan mengembalikan JWT token untuk otorisasi di request berikutnya.
*   **Struktur Request Body (JSON):**
    ```json
    {
      "email": "budi@example.com",
      "password": "password123"
    }
    ```
*   **Aturan Bisnis & Validasi:**
    1.  **Cari User:** Cari data pengguna berdasarkan email. Jika tidak ditemukan, kembalikan HTTP 401 Unauthorized (Pesan: `"invalid email or password"`).
    2.  **Verifikasi Sandi:** Cocokkan hash sandi DB dengan input menggunakan `bcrypt.CompareHashAndPassword`. Jika tidak cocok, kembalikan HTTP 401 Unauthorized.
    3.  **Generate JWT:** Buat token JWT yang ditandatangani menggunakan `JWT_SECRET`.
        -   **Payload Claim:** Wajib menyertakan `UserID` (sebagai `sub`) dan status `IsAdmin`.
        -   **Respon Sukses:** Mengembalikan token JWT berformat JSON.

---

### 2.3 Manajemen Profil & Toko (Terproteksi JWT)

#### A. Pembaruan Profil Sendiri (`PUT /api/profile`)
*   **Akses:** Terproteksi JWT (User Biasa & Admin)
*   **Request Body:** `nama`, `tentang`, `pekerjaan`, `no_hp` (Opsional/Parsial)
*   **Aturan:** 
    -   Sistem memperbarui data profil milik pengguna yang sedang login berdasarkan `UserID` yang diekstrak dari JWT context.
    -   Jika memperbarui `no_hp`, wajib dilakukan pengecekan apakah nomor tersebut sudah digunakan oleh user lain untuk mencegah error duplikasi database.

#### B. Pembaruan Profil Target (`PUT /api/users/{id}`)
*   **Akses:** Terproteksi JWT
*   **Aturan:** Sistem membatasi operasi ini dengan **Ownership Rules**. Pengguna hanya diperbolehkan mengupdate profil dirinya sendiri. Jika `UserID` login != `{id}` target, kembalikan HTTP 403 Forbidden.

#### C. Pembaruan Toko Sendiri (`PUT /api/my-shop`)
*   **Akses:** Terproteksi JWT
*   **Request Body:** `nama_toko`, `url_toko`, `no_hp`, `url_foto`
*   **Aturan:** Memperbarui data Toko yang dimiliki oleh user yang sedang login.

#### D. Pembaruan Toko Target (`PUT /api/shops/{id}`)
*   **Akses:** Terproteksi JWT
*   **Aturan:** **Ownership Rules**. Hanya pemilik Toko dengan ID `{id}` yang diperbolehkan mengubahnya. Jika tidak cocok, kembalikan HTTP 403 Forbidden.

---

## 🔒 3. Role-Based Access Control (RBAC) Specification

Sistem membagi akses berdasarkan peran berikut:
1.  **Anonymous (Klien Publik):** Dapat mengakses pendaftaran, login, daftar produk publik, detail produk publik, dan daftar kategori produk.
2.  **Authenticated User:** Dapat mengakses semua endpoint di bawah `/api` untuk data miliknya sendiri (Profil, Toko, Alamat, Produk Tokonya, dan checkout belanja).
3.  **Administrator:** Dapat mengakses seluruh endpoint Authenticated User, ditambah endpoint administratif khusus di bawah prefix `/api/admin` seperti pengelolaan penuh master **Kategori** (`POST`, `PUT`, `DELETE /api/admin/categories`).

---

## 🧪 4. Kriteria Penerimaan & Pengujian (Acceptance Criteria)

*   **Happy Path (AUTH-001):** Request pendaftaran lengkap dan valid berhasil membuat akun user baru dan toko terkait secara simultan, dan mengembalikan HTTP 201 Created.
*   **Duplikasi Data (AUTH-002):** Request pendaftaran dengan email atau nomor hp yang sudah terdaftar di database menghasilkan respon HTTP 400 Bad Request (bukan internal server error).
*   **Login Sukses (AUTH-003):** Login dengan email & kata sandi yang valid mengembalikan HTTP 200 OK beserta token JWT berformat JSON.
*   **Login Gagal (AUTH-004):** Login dengan kata sandi salah menghasilkan respon HTTP 401 Unauthorized.
*   **Proteksi Profil Orang (USR-002):** Request `PUT /api/users/1` oleh pengguna dengan ID login 2 ditolak secara konsisten dengan status HTTP 403 Forbidden atau 404 Not Found.
