# 🗺️ Blueprint Skenario Pengujian (Test Cases Mapping)

Dokumen ini adalah "Buku Induk" yang memetakan seluruh file pengujian (`_test.go`) baik yang **SUDAH DIBUAT** maupun yang **AKAN DIBUAT DI MASA DEPAN** untuk menutupi 100% dari ke-28 Endpoint API kita.

---

## 🧪 1. UNIT TESTS (Lokasi: `tests/unit/`)
*Murni menguji Business Logic di Service Layer menggunakan Mock Repository tanpa sentuhan Database.*

### 📄 `auth_service_test.go` (✅ SUDAH DIBUAT)
- [x] `TestAuthService_Register_Success`: Memastikan password ter-*hash* (Bcrypt) dan *slug* toko tercipta, lalu memanggil repo simpan.
- [x] `TestAuthService_Register_DuplicateEmail`: Memastikan *error* terlempar langsung dari logika jika *Mock* mendeteksi duplikat tanpa menyentuh fungsi *Create*.
- [ ] `TestAuthService_Login_Valid`: Memastikan token JWT ter-*generate* dengan benar jika validasi *password bcrypt* cocok.
- [ ] `TestAuthService_UpdateProfile`: Memastikan logika pembaruan profil user (RBAC dan validasi parameter) bekerja sempurna.

### 📄 `shop_service_test.go` (🚀 MASA DEPAN)
- [ ] `TestShopService_UpdateMyShop`: Memastikan pembuatan URL toko (slug) tervalidasi dengan baik saat _update_.
- [ ] `TestShopService_UpdateShopByID`: Memastikan hanya Admin yang bisa memperbarui toko orang lain tanpa *error*.

### 📄 `category_service_test.go` (🚀 MASA DEPAN)
- [ ] `TestCategoryService_AdminCreate`: Memastikan hanya Admin yang lolos pemeriksaan peran untuk membuat kategori.
- [ ] `TestCategoryService_AdminDelete`: Memastikan kategori bisa dihapus dan divalidasi keamanannya agar tidak menghancurkan relasi produk.

### 📄 `product_service_test.go` (🚀 MASA DEPAN)
- [ ] `TestProductService_Upload_InvalidMime`: Memastikan file *Magic Bytes* palsu tertolak sebelum masuk DB.
- [ ] `TestProductService_CreateSlug`: Memastikan nama produk "Laptop Asus ROG" diubah menjadi *slug* `laptop-asus-rog-uuid`.

### 📄 `checkout_service_test.go` (🚀 MASA DEPAN)
- [ ] `TestCheckoutService_CalculateTotal`: Memastikan kalkulasi harga barang dikali kuantitas sudah tepat.
- [ ] `TestCheckoutService_IdempotentHashGen`: Memastikan rumus MD5 `DataHash` menghasilkan *string* yang identik untuk produk yang sama persis.

### 📄 `location_service_test.go` (🚀 MASA DEPAN)
- [ ] `TestLocationService_ValidateWilayahChain`: Memastikan rantai Provinsi -> Kota -> Kecamatan -> Kelurahan tidak ada yang dipalsukan.
- [ ] `TestLocationService_CacheStampedeJitter`: Memastikan komputasi nilai pengacakan (Jitter) Redis bekerja.

---

## 🌍 2. INTEGRATION TESTS (Lokasi: `tests/integration/`)
*Menguji sistem End-to-End API (Handler -> Repo -> DB) menggunakan GORM In-Memory SQLite.*

### 📄 `auth_test.go` (✅ SUDAH DIBUAT)
- [x] `TestRegister_Valid_AutoCreateToko`: **[AUTH-001]** `POST /register` -> User dan Toko tercipta bersamaan.
- [x] `TestRegister_Duplicate`: **[AUTH-002]** `POST /register` -> Melempar HTTP 400 jika *email* / *no_hp* ganda.
- [x] `TestAdminRoute_Forbidden`: Memastikan RBAC menolak User masuk ke rute Admin.
- [ ] `TestAuth_Login_Success`: **[AUTH-003]** `POST /login` -> Mengembalikan Bearer Token valid.
- [ ] `TestAuth_Login_Fail`: **[AUTH-004]** `POST /login` -> Mengembalikan 401 Unauthorized jika sandi salah.
- [ ] `TestAuth_UpdateProfile_Forbidden`: **[USR-002]** `PUT /api/users/{id}` -> Memastikan tidak bisa update profil orang lain.

### 📄 `shop_test.go` (🚀 MASA DEPAN)
- [ ] `TestShop_Update`: `PUT /api/my-shop` -> Sukses memperbarui nama dan foto.
- [ ] `TestShop_AdminUpdate`: `PUT /api/shops/{id}` -> Admin merubah properti toko orang lain.

### 📄 `category_test.go` (🚀 MASA DEPAN)
- [ ] `TestCategory_PublicList`: `GET /categories` -> Mengembalikan semua list.
- [ ] `TestCategory_AdminFlow`: `POST`, `GET`, `PUT`, `DELETE /api/admin/categories/{id}` -> Flow manajemen kategori oleh Admin.

### 📄 `product_test.go` (🚀 MASA DEPAN)
- [ ] `TestProduct_Upload_Valid`: **[PROD-001]** `POST /api/my-products` -> Upload metadata JSON dan file JPG sukses.
- [ ] `TestProduct_Upload_InvalidMime`: Mengunggah file `.sh` bertopeng `.jpg` ditolak (415 Unsupported Media Type).
- [ ] `TestProduct_Pagination`: **[PROD-002]** `GET /products` -> Cursor-based pagination berfungsi.
- [ ] `TestProduct_Edit_Forbidden`: **[PROD-003]** `PUT /api/my-products/{id}` -> Edit produk toko lain ditolak.
- [ ] `TestProduct_SoftDelete`: Memastikan produk yang dihapus (`deleted_at`) disembunyikan (*Soft Delete Rule*).

### 📄 `transaction_test.go` (✅ SUDAH DIBUAT Sebagian)
- [x] `TestTransaction_ValidCheckout`: **[TRX-001]** `POST /api/transactions` -> 1 checkout memotong persis 1 stok.
- [x] `TestTransaction_InsufficientStock`: **[PROD-004]** `POST /api/transactions` -> Batal total jika stok kurang.
- [x] `TestTransaction_IdempotentSnapshot`: **[TRX-002]** `POST /api/transactions` -> Integritas harga historis terjaga walau harga master berubah.
- [x] `TestTransaction_Concurrency_FlashSale`: **(Stress Test)** 50 paralel checkout tertahan `FOR UPDATE`.
- [ ] `TestTransaction_GetMyTransactions`: `GET /api/my-transactions` -> Menampilkan list belanja user yang sedang login.

### 📄 `wilayah_test.go` (🚀 MASA DEPAN)
- [ ] `TestWilayah_EMSifaProxy`: `GET /api/provinsi`, `GET /api/kota/{id}`, `GET /api/kecamatan/{id}`, `GET /api/kelurahan/{id}` -> E2E pengambilan data wilayah pihak ketiga.

### 📄 `alamat_test.go` (🚀 MASA DEPAN)
- [ ] `TestAlamat_Create_Valid`: **[ADDR-001]** `POST /api/my-addresses` -> Hirarki alamat sukses divalidasi.
- [ ] `TestAlamat_Create_Invalid`: **[ADDR-003]** Memasukkan ID Kelurahan yang bukan milik Kecamatan tersebut ditolak.
- [ ] `TestAlamat_Delete_Forbidden`: **[ADDR-002]** Menghapus alamat milik user lain ditolak.
- [ ] `TestAlamat_DetailWilayah`: `GET /api/my-addresses/{id}/wilayah` -> Mengambil detail teks provinsi, kota, kecamatan, dari EMSifa berdasarkan ID Alamat.
