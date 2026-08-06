# 🏗️ Arsitektur Pengujian (Strict Clean Architecture)

Dokumen ini mendefinisikan aturan ketat mengenai pemisahan kode pengujian (*Testing*) dari logika bisnis produksi di proyek Rakamin Evermos Backend. Aturan ini bersifat wajib dan tidak dapat ditawar untuk menjaga folder `domain` tetap 100% suci (*Sacred Domain*).

## 🚫 Larangan Keras
1. **DILARANG** meletakkan file berakhiran `_test.go` di dalam folder `internal/domain/...`.
2. **DILARANG** meletakkan file *Mock* (objek bohongan) di dalam folder `internal/domain/...`.
3. Semua urusan pengujian (Unit Test, Integration Test, Mocks) harus diisolasi total di dalam direktori `tests/`.

---

## 📂 Struktur Direktori Pengujian yang Benar

```text
tests/
├── mocks/                  <-- Tempat menyimpan SEMUA implementasi Mock Interface
│   ├── UserRepository.go
│   ├── ProductRepository.go
│   └── (File generate dari mockery)
│
├── unit/                   <-- Tempat menyimpan SEMUA Unit Test (Menguji Service Layer)
│   ├── auth_service_test.go
│   ├── product_service_test.go
│   └── (File test lainnya)
│
└── integration/            <-- Tempat menyimpan SEMUA Integration Test (In-Memory SQLite)
    ├── auth_test.go
    ├── transaction_test.go
    └── (File test lainnya)
```

---

## 🧪 1. Unit Testing (Service Layer)
- **Tujuan:** Menguji kemurnian *Business Logic* (seperti algoritma enkripsi, perhitungan diskon, pembuatan *slug*, dsb) tanpa melibatkan *Database* sungguhan.
- **Pendekatan:** Menggunakan file-file dari `tests/mocks/` (dibantu oleh library `github.com/stretchr/testify/mock`).
- **Lokasi:** `tests/unit/`
- **Kecepatan Target:** < 5ms per modul.
- **Cakupan Pengujian Wajib (What to Test):**
  1. **Algoritma & Kalkulasi:** Perhitungan total belanja, diskon, hashing MD5 *Idempotent Snapshot*, dan komputasi *Bcrypt/JWT*.
  2. **Manipulasi Data:** Logika pembuatan URL/Slug Toko, format nomor telepon, atau pengolahan *String*.
  3. **Percabangan Bisnis (If/Else):** Validasi hak akses (Admin vs User), limitasi stok awal.
  4. **Penanganan Error (Error Handling):** Memastikan *Service* mengembalikan pesan *error* yang ramah jika *Mock Repository* sengaja disuruh melempar *error* aneh.

## 🌍 2. Integration Testing (Repository & Handler Layer)
- **Tujuan:** Menguji eksekusi antarmuka Database SQL, *Row Locking* (`FOR UPDATE`), pendeteksian *Unique Constraints*, dan perilaku End-to-End.
- **Pendekatan:** Menggunakan *In-Memory Database* murni (seperti `github.com/glebarez/sqlite`) yang di- *reset* di setiap *Test Case*.
- **Lokasi:** `tests/integration/`
- **Kecepatan Target:** < 500ms per modul.
- **Cakupan Pengujian Wajib (What to Test):**
  1. **Integritas Konstrain Database:** Uji kegagalan saat mencoba memasukkan `email` atau `no_hp` duplikat (menguji `UNIQUE`).
  2. **Relasi GORM (Eager Loading):** Pastikan kueri *Join* (`Preload`) mengambil data yang tepat (misal: mengambil Transaksi harus ikut membawa data Alamat & LogProduk).
  3. **Concurrency & Atomic Locks:** Simulasi peperangan *goroutine* / *Flash Sale* untuk menguji `clause.Locking{Strength: "UPDATE"}` agar tidak terjadi *Overselling*.
  4. **Cascading Deletes:** Memastikan saat `User` di-*delete*, entitas `Toko` dan `Alamat`-nya ikut hilang secara otomatis (Jika didefinisikan `OnDelete:CASCADE`).
  5. **Skenario End-to-End (E2E):** Menembak rute API melalui HTTP dan memastikan respons JSON `{"status": "success"}` terbentuk sempurna.

> [!IMPORTANT]
> Dengan mematuhi arsitektur pemisahan ini, *Build* biner produksi golang di dalam folder `internal/` dijamin bersih dan bebas dari *library testing* eksternal yang dapat membengkakkan ukuran *file deployment*.
