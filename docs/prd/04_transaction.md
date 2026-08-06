# 💳 04. Modul 4: Checkout Transaksi (Atomic Guard & Idempotent Snapshot)

## 📌 1. Deskripsi Modul
Modul ini menangani inti transaksi belanja e-commerce (*checkout*). Modul ini bertanggung jawab memproses keranjang belanja, memvalidasi dan memotong stok barang secara aman dari *race condition* menggunakan mekanisme penguncian atomik (*Atomic Guard*), serta membuat rekaman riwayat harga belanja statis secara efisien melalui teknik pencocokan *hash* (*Idempotent Snapshot*).

---

## 🛠️ 2. Functional Requirements & Endpoints

### 2.1 Buat Transaksi Baru / Checkout (`POST /api/transactions`)
*   **Akses:** Terproteksi JWT (Pembeli)
*   **Header Wajib:** `X-Idempotency-Key` (Berupa UUID v4 unik untuk mencegah pemrosesan transaksi ganda akibat klik berulang).
*   **Struktur Request Body (JSON):**
    ```json
    {
      "alamat_id": 3,
      "cart_items": [
        {
          "product_id": 12,
          "kuantitas": 2
        },
        {
          "product_id": 15,
          "kuantitas": 1
        }
      ]
    }
    ```
*   **Aturan Validasi & Alur Checkout:**
    1.  **Validasi Alamat:** Alamat dengan `alamat_id` wajib ada dan merupakan milik user yang sedang login.
    2.  **Mulai Transaksi DB:** Buka sesi transaksi database (`tx := db.Begin()`).
    3.  **Atomic Guard (Row Locking):**
        -   Sistem wajib mengunci baris produk yang dibeli menggunakan klausa `FOR UPDATE`.
        -   Validasi apakah stok produk di database mencukupi kuantitas pembelian. Jika kurang, langsung batalkan transaksi (*Rollback*) dan kembalikan HTTP 400 Bad Request.
        -   Kurangi stok produk master: `Stok = Stok - Kuantitas`, lalu simpan perubahan stok.
    4.  **Idempotent Snapshotting:**
        -   Sistem mencocokkan hash produk belanja dengan tabel `LogProduk`.
        -   Jika identik, gunakan `LogProdukID` yang sudah ada untuk dikaitkan ke `DetailTrx`.
        -   Jika berbeda atau belum pernah ada, buat baris *snapshot* baru di tabel `LogProduk`.
    5.  **Simpan Transaksi:**
        -   Hitung total belanja produk.
        -   Buat entitas `Trx` (dengan status default `"PENDING"`) dan `DetailTrx` yang mengikat `LogProdukID` terkait.
        -   Commit transaksi DB.

---

### 2.2 Riwayat Transaksi Pengguna (`GET /api/my-transactions`)
*   **Akses:** Terproteksi JWT (Pembeli)
*   **Parameter Paginasi (Query Params):** `page`, `limit`
*   **Aturan Keamanan:** Hanya mengembalikan daftar transaksi milik pengguna yang sedang login. Transaksi milik user lain dilarang keras muncul dalam respon ini.

---

## 🔒 3. Penjagaan Stok Atomik & Isolasi Transaksi (Atomic Guard Spec)

Selama promosi besar atau Flash Sale, ribuan pembeli dapat mencoba melakukan checkout pada satu produk yang sama secara bersamaan. Untuk mencegah barang terjual melebihi stok yang tersedia (*oversold*), sistem menerapkan aturan berikut:

### 3.1 Strict Row Locking (`FOR UPDATE`)
Saat mengambil data produk untuk validasi stok di dalam transaksi DB, sistem wajib mengunci baris tersebut dari operasi tulis atau baca transaksi lain menggunakan `SELECT ... FOR UPDATE`:
```go
// Penegakan Row Locking di tingkat Repository
tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, productID)
```

### 3.2 Strict Lock Isolation (Zero Network/Disk I/O)
> [!IMPORTANT]
> Menahan *Row Lock* database terlalu lama dapat mengunci sistem, memicu kegagalan transaksi massal (*deadlocks*), dan menurunkan performa server secara ekstrem.
> 
> **Aturan Penegakan Kinerja:**
> -   Selama transaksi database aktif berjalan (`db.Begin()` hingga `db.Commit()`), **DILARANG KERAS** melakukan operasi I/O yang lambat seperti pemanggilan HTTP API eksternal (EMSifa) atau membaca/menulis file fisik ke disk.
> -   Semua validasi wilayah dan pemrosesan file harus diselesaikan di luar scope transaksi DB.
> -   Target durasi siklus transaksi database terisolasi ini harus selesai di bawah **50 milidetik** per request.

---

## 💾 4. Idempotent Snapshotting (Integritas Riwayat Harga)

Tabel `LogProduk` bertindak sebagai repositori penyimpanan historis harga dan nama produk saat checkout berlangsung. Untuk mencegah tabel ini membengkak dengan data duplikat yang tidak perlu, sistem menerapkan teknik **Hash Matching**:

### 4.1 MD5 DataHash Formula
Setiap baris data di tabel `LogProduk` memiliki kolom `DataHash` yang unik. Rumus hash didasarkan pada karakteristik unik produk:
$$\text{DataHash} = \text{MD5}(\text{ProductID} + \text{NamaProduk} + \text{HargaKonsumen} + \text{DeskripsiTeks})$$
*Kolom `DataHash` ini dikonfigurasi sebagai Unique Index di database MySQL.*

### 4.2 Alur Pencocokan Hash (Idempotent Flow)
Ketika transaksi memproses suatu produk:
1.  Sistem menghitung nilai MD5 Hash produk tersebut saat ini.
2.  Sistem mencari di tabel `LogProduk` apakah sudah ada baris dengan `DataHash` yang sama.
3.  **Hash Match (Cache Hit):** Jika ditemukan, detail transaksi (`DetailTrx`) langsung mengikat `LogProduk.ID` tersebut tanpa perlu membuat baris baru.
4.  **Hash Miss (Cache Miss):** Jika tidak ditemukan, sistem menyisipkan baris *snapshot* baru ke tabel `LogProduk` lalu mereferensikan ID baris baru tersebut.
*Teknik ini menghemat kapasitas penyimpanan database hingga 80% dari penyimpanan snapshot konvensional.*

---

## 🧪 5. Kriteria Penerimaan & Pengujian (Acceptance Criteria)

*   **Checkout Sukses (TRX-001):** Melakukan checkout barang dengan stok mencukupi menghasilkan status HTTP 201 Created dan mengurangi stok produk master secara akurat.
*   **Checkout Stok Kurang (PROD-004):** Mencoba membeli barang dengan jumlah melebihi stok ditolak secara instan dengan respon HTTP 400 Bad Request (stok produk master tidak boleh berkurang atau minus).
*   **Uji Integritas Harga (TRX-002):** Setelah checkout sukses, jika pemilik toko mengubah harga produk master, riwayat transaksi belanja yang diambil dari `GET /api/my-transactions` harus tetap menampilkan harga lama (sesuai log snapshot).
