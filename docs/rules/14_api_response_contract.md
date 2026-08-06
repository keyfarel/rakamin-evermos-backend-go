# 🤝 Kontrak Respons API (API Response Contract)

Dokumen ini mendefinisikan aturan ketat (*Strict Rule*) untuk menjaga konsistensi antara **Dokumentasi Swagger (OpenAPI)** dengan **Respons Server Go yang sebenarnya**.

Perbedaan antara dokumentasi dan kenyataan adalah akar dari *bug* integrasi antara *Frontend* dan *Backend*!

---

## 🚫 Aturan Keras (The Golden Rule)
> **KODE BACKEND (GOLANG) ADALAH SUMBER KEBENARAN UTAMA (SOURCE OF TRUTH). Swagger HARUS tunduk dan menyesuaikan diri dengan kode Go, BUKAN sebaliknya!**

Jika Backend hanya mengembalikan `{"message": "User registered successfully"}`, maka **SWAGGER**-nya yang harus diperbaiki agar mencerminkan realita tersebut. Jangan pernah memodifikasi kode backend yang sudah optimal hanya demi memuaskan dokumentasi Swagger yang halu/berlebihan!

---

## 📦 1. Standar Wrapper Respons (Response Wrapper)
Semua *endpoint* **WAJIB** dibungkus (*wrapped*) menggunakan format standar JSend (sudah diakomodasi oleh `utils.ResponseJSON` dan `utils.ErrorResponseJSON`).

### ✅ Respons Sukses (HTTP 2xx)
```json
{
  "status": "success",
  "data": {
    // Isi data sebenarnya diletakkan di sini.
  }
}
```

### ❌ Respons Gagal (HTTP 4xx / 5xx)
```json
{
  "status": "error",
  "message": "Pesan error"
}
```

---

## 🔍 2. Prosedur Pengecekan Konsistensi (Sync Checklist)

1. **Cek Respons Asli (Golang):** Lihat output aktual yang dikirimkan oleh Handler API melalui Postman / CURL.
2. **Cek Dokumen Swagger:** Lihat apakah skema di `docs/openapi/...` sama persis dengan output asli.
3. **Koreksi Swagger:** Jika terjadi perbedaan (*Drifting*), edit file `.yaml` Swagger agar merepresentasikan respons dari Golang 100% akurat. 

---

## 🛠️ Studi Kasus: Endpoint Register
*Sebuah pelajaran berharga dari kesalahan masa lalu:*

Pada proses `POST /register`, backend Golang hanya mengembalikan pesan sederhana:
```json
{
  "status": "success",
  "data": {
    "message": "User registered successfully"
  }
}
```
*Ini adalah desain yang BENAR* karena endpoint *Auth* tidak memiliki urusan mengembalikan data relasional berat (seperti data Toko dan User Detail) tepat setelah register. Pengguna cukup mendapatkan notifikasi sukses, lalu disuruh melakukan `Login`.

Namun, Swagger sebelumnya secara salah mendokumentasikan bahwa register mengembalikan seluruh objek `User` dan `Toko`.
**Solusi yang benar:** Ubah skema *Response* di Swagger menjadi skema `MessageOnlyResponse` agar sesuai dengan realita backend. Jangan mengubah backend menjadi kembung (*bloated*)!

---

## 🛠️ Studi Kasus: Endpoint Register
*Sebuah pelajaran berharga dari kesalahan masa lalu:*

**Kenyataan di `auth/handler.go` (BENAR):**
```json
{
  "status": "success",
  "data": {
    "message": "User registered successfully"
  }
}
```

**Janji Swagger (`POST /register`) yang HALU (SALAH):**
```json
{
  "status": "success",
  "data": {
    "message": "User registered successfully",
    "id": 1,
    "nama": "Budi Santoso",
    "email": "budi@example.com",
    "toko": {
      "id": 5,
      "nama_toko": "Toko Budi Santoso"
    }
  }
}
```
**Solusi yang benar:** Karena kode Backend (Go) adalah *Source of Truth*, maka **SWAGGER-nya yang HARUS direvisi** dengan membuang skema properti `id`, `nama`, `email`, dan `toko`. Jangan pernah mengubah kode Go yang sudah efisien hanya demi memuaskan Swagger yang *bloated*!
