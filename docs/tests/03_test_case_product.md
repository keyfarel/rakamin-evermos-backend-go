# 🧪 Test Case Modul 3: Manajemen Produk & Proteksi Injeksi Berkas

Dokumen ini berisi skenario pengujian untuk pengelolaan inventaris produk dan perlindungan unggahan *Multipart Form-Data*.

| ID Test | Skenario Uji | Tipe | Langkah Pengujian / Input | Ekspektasi Hasil (Response & DB) |
| :--- | :--- | :--- | :--- | :--- |
| **TC-0301** | Unggah Gambar Produk Valid | Positive | `POST /api/my-products` membawa payload teks dan file `.jpg` asli ukuran 1.5MB. | • HTTP 201 Created<br>• File berhasil dibaca dan produk tersimpan di DB. |
| **TC-0302** | Proteksi Ukuran File Melebihi Batas (Memory Exhaustion) | Negative | `POST /api/my-products` mengunggah file gambar berukuran 5MB. | • HTTP 413 Payload Too Large atau dihentikan langsung dengan menolak file di atas 2MB. |
| **TC-0303** | Proteksi Penyamaran Ekstensi Berkas (Magic Bytes Guard) | Negative | `POST /api/my-products` mengunggah file bernama `malware.jpg` tetapi isi aslinya adalah skrip PHP/Shell. | • HTTP 415 Unsupported Media Type atau HTTP 400 Bad Request<br>• Deteksi MIME asli mendapati bukan gambar, sistem menolak berkas sebelum disimpan ke disk. |
