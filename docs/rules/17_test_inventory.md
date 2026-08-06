# 🧪 Inventory Test Cases

Dokumen ini adalah *"Interface"* atau antarmuka rangkuman untuk memudahkan Anda melihat daftar seluruh fungsi pengujian (*Test Functions*) yang telah berjalan dan mem- *cover* kode kita.

Total terdapat **21 Skenario Pengujian** (12 *Integration*, 9 *Unit*).

## 🌍 Integration Tests (End-to-End API)
Berlokasi di `tests/integration/` menggunakan *In-Memory SQLite*.

### Modul Auth & User
- `TestRegister_Valid_AutoCreateToko`: Memastikan user baru otomatis dibuatkan entitas Toko.
- `TestRegister_Duplicate`: Memastikan pendaftaran dengan email ganda ditolak.
- `TestAuth_Login_Success`: Memastikan alur *login* memberikan token JWT valid.
- `TestAuth_UpdateProfile`: Memastikan JWT tervalidasi dan profil berhasil diubah.
- `TestAdminRoute_Forbidden`: Memastikan proteksi RBAC berfungsi (menendang *user* non-admin).

### Modul Toko & Katalog
- `TestShop_Update`: Memastikan profil toko berhasil diubah (*ownership*).
- `TestCategory_FullFlow`: Memastikan admin bisa membuat, dan user bisa melihat kategori.
- `TestProduct_PublicList`: Memastikan daftar produk bisa diakses publik (beserta *pagination*).

### Modul Transaksi & Flash Sale
- `TestTransaction_ValidCheckout`: Memastikan *checkout* keranjang berstatus valid.
- `TestTransaction_InsufficientStock`: Memastikan transaksi gagal jika stok minus.
- `TestTransaction_Concurrency_FlashSale`: Memastikan logika *Row Locking* (FOR UPDATE) mencegah minus saat dibombardir.
- `TestTransaction_IdempotentSnapshot`: Memastikan sistem Hash Snapshot aktif.

---

## 🔬 Unit Tests (Service Layer)
Berlokasi di `tests/unit/` menggunakan `stretchr/testify/mock`.

### Modul Auth & User
- `TestAuthService_Register_Success`
- `TestAuthService_Register_DuplicateEmail`
- `TestAuthService_Login_Valid`
- `TestAuthService_UpdateProfile`

### Modul Toko & Katalog
- `TestShopService_UpdateMyShop`
- `TestCategoryService_AdminCreate`
- `TestCategoryService_GetAll`
- `TestProductService_FindAll`

### Modul Transaksi
- `TestTrxService_GetTransactionHistory`
