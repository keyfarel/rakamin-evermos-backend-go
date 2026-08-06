# 🗺️ 02. Modul 2: Validasi Wilayah Berjenjang & Resiliensi Cache

## 📌 1. Deskripsi Modul
Modul ini mengelola alamat pengiriman pengguna dan melakukan validasi berjenjang (Provinsi ➔ Kota ➔ Kecamatan ➔ Kelurahan) berdasarkan integrasi data wilayah statis dari API eksternal (EMSifa). Modul ini juga menerapkan optimasi performa melalui *In-Memory Caching* dan resiliensi cache untuk menanggulangi *network latency* serta mencegah *cache stampede*.

---

## 🛠️ 2. Functional Requirements & Endpoints

### 2.1 Manajemen Alamat Pengguna (Terproteksi JWT)

#### A. Tambah Alamat Baru (`POST /api/my-addresses`)
*   **Akses:** Terproteksi JWT (User Biasa & Admin)
*   **Tujuan:** Menyimpan alamat pengiriman baru untuk pengguna setelah memvalidasi seluruh ID wilayah administratif secara hierarkis.
*   **Struktur Request Body (JSON):**
    ```json
    {
      "judul_alamat": "Kantor Pusat",
      "nama_penerima": "Budi Santoso",
      "no_hp": "081234567890",
      "detail_alamat": "Gedung A Lantai 5, Jl. Jend. Sudirman No. 1",
      "province_id": "32",
      "city_id": "3273",
      "district_id": "3273080",
      "village_id": "3273080001"
    }
    ```
*   **Aturan Validasi Wilayah Berjenjang:**
    Sistem wajib memverifikasi kecocokan data wilayah secara hierarkis sebelum menyimpan ke database:
    1.  `ProvinceID` harus terdaftar di sistem nasional.
    2.  `CityID` harus valid dan terbukti berada di bawah naungan `ProvinceID` yang diberikan.
    3.  `DistrictID` harus valid dan terbukti berada di bawah naungan `CityID` yang diberikan.
    4.  `VillageID` harus valid dan terbukti berada di bawah naungan `DistrictID` yang diberikan.
    *Jika rantai validasi di atas terputus atau terdapat kecocokan ID yang salah, batalkan penyimpanan dan kembalikan respon HTTP 400 Bad Request.*

---

#### B. Dapatkan Detail Wilayah Lengkap (`GET /api/my-addresses/{id}/wilayah`)
*   **Akses:** Terproteksi JWT
*   **Tujuan:** Mengembalikan representasi teks lengkap dari wilayah administratif alamat pengiriman.
*   **Aturan Kepemilikan (Ownership Rules):** Hanya pemilik alamat tersebut yang diperbolehkan memanggil endpoint ini. Jika ID login tidak cocok dengan pemilik alamat, kembalikan HTTP 403 Forbidden atau 404 Not Found.
*   **Respon Sukses (JSON):**
    ```json
    {
      "status": "success",
      "data": {
        "wilayah_detail": "Kel. Coblong, Kec. Coblong, Kota Bandung, Jawa Barat"
      }
    }
    ```

---

### 2.2 Endpoint Informasi Wilayah Publik (Tanpa Auth)

Untuk memfasilitasi antarmuka klien saat memilih wilayah secara dinamis, sistem mengekspos endpoint berikut:
*   `GET /api/provinsi` — Mendapatkan daftar seluruh provinsi Indonesia.
*   `GET /api/kota/{prov_id}` — Daftar kota berdasarkan ID provinsi.
*   `GET /api/kecamatan/{kota_id}` — Daftar kecamatan berdasarkan ID kota.
*   `GET /api/kelurahan/{kec_id}` — Daftar kelurahan berdasarkan ID kecamatan.

---

## ⚡ 3. Strategi Resiliensi & Optimasi Cache (Anti Cache Stampede)

Penyediaan data wilayah administratif sangat bergantung pada koneksi internet server ke API EMSifa di GitHub Pages. Untuk memastikan kestabilan dan latensi yang rendah, sistem menerapkan mekanisme berikut:

### 3.1 In-Memory Caching & sync.RWMutex
Karena data administratif Indonesia bersifat **statis** (jarang berubah), wilayah yang sudah pernah diminta oleh pengguna akan disimpan ke dalam *In-Memory Cache* (atau Redis) di sisi server:
-   **Cache Hit:** Validasi alamat selesai dalam < 1 milidetik karena data diambil langsung dari memori lokal server, memotong 4 kali pemanggilan HTTP eksternal.
-   **Concurrency Protection:** Menggunakan penguncian thread-safe `sync.RWMutex` untuk menjamin keamanan pembacaan cache dari ribuan request konkuren secara bersamaan.

### 3.2 Cache Expiry Jitter (Mitigasi Lonjakan Beban Cache)
> [!TIP]
> **Cache Stampede** terjadi jika ribuan data cache kadaluwarsa pada waktu yang persis sama, memicu lonjakan ribuan request ke database atau API eksternal secara serentak, yang berisiko membuat server *crash* atau *rate-limited*.
>
> **Solusi:**
> Sistem menyuntikkan **Randomized Jitter** pada Expiration Time Cache. 
> -   **TTL Dasar:** 24 jam.
> -   **Jitter acak:** Sistem menambahkan variasi acak antara **1 hingga 3 jam** ekstra pada setiap entri cache.
> -   *Dampaknya, waktu kadaluwarsa entri cache akan menyebar secara acak, sehingga pembaruan cache ke API eksternal berlangsung secara bertahap dan merata.*

### 3.3 Fallback Graceful Degradation
Jika cache kosong (*Cache Miss*), dan koneksi eksternal ke EMSifa mengalami kegagalan, kehilangan paket data, atau *timeout* melebihi batas toleransi **2 detik**, sistem harus:
1.  Menghentikan request eksternal secara aman (*circuit breaker*).
2.  Mengembalikan respon HTTP 503 Service Unavailable dengan pesan `"wilayah service is temporarily unavailable"` tanpa membiarkan request klien menggantung (*stuck*) terlalu lama.

---

## 🧪 4. Kriteria Penerimaan & Pengujian (Acceptance Criteria)

*   **Tambah Alamat Valid (ADDR-001):** Menyimpan alamat dengan ID Provinsi, Kota, Kecamatan, dan Kelurahan yang valid dan terhubung secara hierarki menghasilkan HTTP 201 Created.
*   **Deteksi Wilayah Invalid (ADDR-003):** Memasukkan ID Kelurahan yang tidak berada di bawah Kecamatan yang dikirimkan ditolak dengan respon HTTP 400 Bad Request.
*   **Proteksi Hapus Alamat Orang (ADDR-002):** Upaya menghapus alamat milik User A oleh User B menghasilkan respon HTTP 403 Forbidden atau 404 Not Found secara konsisten.
