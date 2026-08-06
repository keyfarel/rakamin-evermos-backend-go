# 🗺️ Master Data: API Endpoints (Anti-Hallucination)

Dokumen ini adalah **Kebenaran Mutlak (Single Source of Truth)** untuk AI (Gemini) dan tim pengembang mengenai apa saja *endpoint* yang telah dikonfigurasi di dalam `app/main.go`.
**DILARANG MENGHALUSINASIKAN ATAU MENGARANG ENDPOINT BARU.**

Total: **28 Endpoints**

## 🛡️ Modul 1: Auth & Profile
| Method | Rute | Keterangan | Auth |
| :--- | :--- | :--- | :--- |
| `POST` | `/register` | Pendaftaran User & Auto-Create Toko | Public |
| `POST` | `/login` | Mendapatkan JWT Token | Public |
| `PUT` | `/api/profile` | Update profil user yang sedang login | Bearer |
| `PUT` | `/api/users/{id}` | Update profil (Ownership Validation) | Bearer |

## 🏪 Modul 2: Toko (Shop)
| Method | Rute | Keterangan | Auth |
| :--- | :--- | :--- | :--- |
| `PUT` | `/api/my-shop` | Update profil toko milik user login | Bearer |
| `PUT` | `/api/shops/{id}` | Update toko (Ownership Validation) | Bearer |

## 📦 Modul 3: Katalog & Produk
| Method | Rute | Keterangan | Auth |
| :--- | :--- | :--- | :--- |
| `GET` | `/categories` | List Kategori Publik | Public |
| `GET` | `/products` | List Produk (Paginasi) | Public |
| `GET` | `/products/{id}` | Detail Produk Publik | Public |
| `POST` | `/api/my-products` | Buat produk di Toko sendiri (Multipart/2MB) | Bearer |
| `GET` | `/api/my-products/{id}` | Detail produk milik sendiri | Bearer |
| `PUT` | `/api/my-products/{id}` | Edit produk milik sendiri | Bearer |
| `DELETE` | `/api/my-products/{id}` | Hapus produk milik sendiri | Bearer |

## 💼 Modul 4: Transaksi (Checkout)
| Method | Rute | Keterangan | Auth |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/transactions` | Checkout Keranjang (FOR UPDATE Lock) | Bearer |
| `GET` | `/api/my-transactions` | Riwayat pesanan user | Bearer |

## 📍 Modul 5: Wilayah EMSifa & Alamat User
| Method | Rute | Keterangan | Auth |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/provinsi` | List Provinsi (EMSifa Jitter Cache) | Public |
| `GET` | `/api/kota/{prov_id}` | List Kota berdasarkan Provinsi | Public |
| `GET` | `/api/kecamatan/{kota_id}`| List Kecamatan berdasarkan Kota | Public |
| `GET` | `/api/kelurahan/{kec_id}` | List Kelurahan berdasarkan Kecamatan | Public |
| `POST` | `/api/my-addresses` | Tambah Alamat User | Bearer |
| `GET` | `/api/my-addresses` | List Alamat User | Bearer |
| `PUT` | `/api/my-addresses/{id}` | Edit Alamat User | Bearer |
| `DELETE` | `/api/my-addresses/{id}` | Hapus Alamat User | Bearer |
| `GET` | `/api/my-addresses/{id}/wilayah`| Detail Alamat + Nama Wilayah | Bearer |

## 👑 Modul 6: Admin (RBAC)
| Method | Rute | Keterangan | Auth |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/admin/categories` | Buat Kategori Baru | Bearer (Admin) |
| `GET` | `/api/admin/categories/{id}`| Detail Kategori | Bearer (Admin) |
| `PUT` | `/api/admin/categories/{id}`| Edit Kategori | Bearer (Admin) |
| `DELETE`| `/api/admin/categories/{id}`| Hapus Kategori | Bearer (Admin) |
