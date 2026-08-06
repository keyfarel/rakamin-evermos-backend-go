# 10. Swagger OpenAPI Strategy (Split YAML)

Mulai dari versi ini, proyek Rakamin Evermos tidak lagi menggunakan pustaka `swaggo/swag` untuk *auto-generate* anotasi dari kode Go. Seluruh dokumentasi API dikelola murni dalam file konfigurasi YAML (*OpenAPI 3.0*).

## 🚀 Mengapa Aturan Ini Ada?
Menyematkan anotasi (seperti `// @Summary`, `// @Router`) di atas fungsi-fungsi Go sangat mengotori *handler* dan melanggar prinsip kebersihan kode (Clean Code). Hal ini menyebabkan *file bloat* di mana kode dokumentasi jauh lebih panjang daripada logika bisnis itu sendiri.

## 🗂️ Struktur Direktori OpenAPI
Semua spesifikasi OpenAPI harus dipisah-pisah berdasarkan modul (*Domain*) agar mudah dikelola oleh banyak anggota tim (*reduce merge conflicts*).

```text
docs/openapi/
├── main.yaml                <-- Entry point (Info, Servers)
├── components/
│   └── security.yaml        <-- Definisi Bearer JWT
└── paths/
    ├── auth.yaml            <-- Rute /register, /login
    ├── product.yaml         <-- Rute katalog produk
    └── ...                  <-- Modul lainnya
```

## 📜 Cara Menggunakan `$ref`
File `main.yaml` bertindak sebagai lem yang merakit potongan-potongan tersebut. Saat menambahkan modul baru, Anda **wajib** mereferensikannya menggunakan standar OpenAPI lokal:

```yaml
paths:
  /api/v1/new-feature:
    $ref: './paths/new_feature.yaml#/MyEndpoint'
```

## 🚫 Larangan Keras (Negative Constraints)
1. **DILARANG MENGGUNAKAN SWAGGO**: Jangan menginstal atau memanggil `swag init` di repositori ini.
2. **NO INLINE ANNOTATIONS**: Dilarang meletakkan komentar `// @Param` atau semacamnya di file `.go`.
3. **NO MONOLITH YAML**: Jangan menggabungkan seluruh path API ke dalam satu file `main.yaml`. Selalu ekstrak ke folder `paths/`.
4. **NO GENERIC EMPTY OBJECTS**: Setiap respons JSON harus mendefinisikan skema objek `data` secara eksplisit (contoh: menampilkan parameter `token`, objek `user`, `toko`, dll). Tim FE sangat bergantung pada kontrak API ini.

## 📦 Standar Pembungkus Respons (Response Wrapper)
Untuk memastikan konsistensi dengan *response formatter* bawaan Go kita (`utils.SuccessResponseJSON`), **SEMUA** skema respons sukses di dalam `responses.yaml` **wajib** menggunakan struktur standar pembungkus berikut:

```yaml
type: object
properties:
  status:
    type: string
    example: "success"
  data:
    # --- ISI DATA EKSPLISIT SESUAI ENDPOINT DI SINI ---
```

Jangan pernah membuat respons yang sifatnya *flat* (datar) tanpa dibungkus properti `data` (dan di dalam `data` bisa jadi ada `data` lagi jika itu adalah paginasi).
