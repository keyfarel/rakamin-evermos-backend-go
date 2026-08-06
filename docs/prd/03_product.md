# 📦 03. Modul 3: Manajemen Produk & Proteksi Injeksi Berkas

## 📌 1. Deskripsi Modul
Modul ini mencakup pengelolaan siklus hidup produk (CRUD) di Toko milik pengguna, pengunggahan galeri foto produk menggunakan format `Multipart Form-Data`, serta mekanisme perlindungan memori server dan pencegahan injeksi berkas berbahaya (*malicious file uploads*).

---

## 🛠️ 2. Functional Requirements & Endpoints

### 2.1 Tambah Produk Baru (`POST /api/my-products`)
*   **Akses:** Terproteksi JWT (Pemilik Toko)
*   **Format Request:** `multipart/form-data`
*   **Form Fields:**
    -   `product_data` (JSON String):
        ```json
        {
          "nama_produk": "Kaos Polos Premium",
          "slug": "kaos-polos-premium",
          "harga_reseller": 45000,
          "harga_konsumen": 60000,
          "stok": 150,
          "deskripsi": "Bahan katun combed 30s lembut dan dingin.",
          "category_id": 2
        }
        ```
    -   `photos` (Array Berkas Fisik): Gambar-gambar produk (wajib minimal 1 file gambar).
*   **Aturan Validasi Bisnis:**
    1.  **Wajib:** `NamaProduk`, `HargaKonsumen`, `Stok`, `CategoryID` tidak boleh kosong atau bernilai negatif.
    2.  **Kepemilikan Toko:** Produk otomatis diasosiasikan dengan `TokoID` milik pengguna yang sedang login.

---

### 2.2 Pembaruan Produk (`PUT /api/my-products/{id}`)
*   **Akses:** Terproteksi JWT (Hanya Pemilik Toko Terkait)
*   **Format:** Mendukung `application/json` (untuk pembaruan teks saja) dan `multipart/form-data` (jika ingin mengganti/menambah berkas foto).
*   **Aturan Kepemilikan (Ownership Rules):**
    Sistem wajib melakukan verifikasi kepemilikan produk. Pemilik toko dilarang keras mengedit produk milik toko lain. GORM wajib menggabungkannya dalam satu instruksi update yang aman:
    ```go
    res := db.Where("id = ? AND toko_id = ?", productID, merchantTokoID).Updates(&updatedData)
    ```
    *Jika `res.RowsAffected == 0`, kembalikan HTTP 403 Forbidden atau 404 Not Found secara konsisten.*

---

### 2.3 Penghapusan Produk (`DELETE /api/my-products/{id}`)
*   **Akses:** Terproteksi JWT (Hanya Pemilik Toko Terkait)
*   **Aturan:** Menghapus produk dari database (Menggunakan pola **Soft Delete**). 

---

### 2.4 Endpoint Produk Publik (Tanpa Auth)
*   `GET /products` — Menampilkan daftar seluruh produk dengan sistem **Cursor-based Pagination** (`last_id` dan `limit`) untuk meningkatkan efisiensi pembacaan database.
*   `GET /products/{id}` — Detail produk publik beserta galeri fotonya.

---

## 🔒 3. Proteksi Unggahan File (Upload File Guard Specification)

Pengunggahan file ke server merupakan salah satu celah keamanan terbesar (*Insecure File Upload*). Untuk menanggulangi ancaman seperti eksekusi skrip ilegal di server, penyamaran ekstensi file (*Extension Spoofing*), dan kehabisan memori RAM server (*RAM Exhaustion*), sistem menerapkan aturan perlindungan berikut:

### 3.1 Memory Bound Limit (Perlindungan RAM & Storage)
Untuk mencegah penyerang mengirimkan file berukuran raksasa yang dapat menghabiskan memori RAM server, Handler wajib membatasi kapasitas maksimum HTTP request body stream sebelum diproses:
1.  Gunakan pembatas input maksimal **2MB per berkas** via `http.MaxBytesReader` pada Handler.
2.  Jika ukuran request melebihi batas, server otomatis menolak request dan mengembalikan status HTTP 413 Payload Too Large.

### 3.2 Magic Bytes Validation (MIME Type Asli)
> [!CAUTION]
> Penyerang sering kali mengganti ekstensi berkas berbahaya (seperti skrip PHP atau shell script `.php`, `.sh`, `.exe`) menjadi ekstensi gambar (`.jpg`, `.png`) untuk mengelabuhi server.
> 
> **Aturan Penegakan Keamanan:**
> -   Sistem **dilarang keras** memercayai jenis berkas hanya berdasarkan ekstensi namanya atau header `Content-Type` bawaan dari request klien.
> -   Sistem wajib membaca **512 bytes pertama** dari konten file yang diunggah dan mendeteksi tipe media aslinya menggunakan fungsi `http.DetectContentType` (analisis *Magic Bytes* berkas).
> -   Tipe file yang diperbolehkan hanyalah: `image/jpeg`, `image/png`, `image/webp`.
> -   Jika berkas tidak sesuai tipe di atas, tolak mentah-mentah request dan kembalikan respon HTTP 415 Unsupported Media Type.

---

## ♻️ 4. Pencegahan Kebocoran File Disk (Zero Disk Bloat Rule)

Ketika produk dihapus (`DELETE`) atau foto produk diganti dengan yang baru (`PUT`), berkas gambar lama yang tersimpan di direktori fisik `/uploads` server **tidak boleh dibiarkan menumpuk**.
-   **Tindakan Pembersihan:** Handler/Service wajib menghapus file fisik lama secara aman dari disk server menggunakan modul `os.Remove(filePath)`.
-   Hal ini menjamin penggunaan kapasitas harddisk server tetap efisien dan tidak terbuang sia-sia oleh berkas sampah.

---

## 🧪 5. Kriteria Penerimaan & Pengujian (Acceptance Criteria)

*   **Upload Produk Valid (PROD-001):** Menyertakan metadata produk JSON yang valid dan berkas gambar riil (bertipe JPG/PNG) menghasilkan respon HTTP 201 Created.
*   **Pagination & Filter (PROD-002):** Request produk publik mendukung query parameter `limit` dan `page`/`last_id` dan berhasil mengembalikan daftar produk.
*   **Edit Produk Orang Lain (PROD-003):** Pengguna B mencoba mengirimkan request `PUT` ke ID produk milik Pengguna A secara konsisten ditolak dengan HTTP 403 Forbidden atau 404 Not Found.
*   **Penolakan File Berbahaya:** Mengunggah file teks biasa (.txt) atau skrip (.sh) bertopeng ekstensi .jpg ditolak secara instan dengan respon HTTP 415 Unsupported Media Type.
