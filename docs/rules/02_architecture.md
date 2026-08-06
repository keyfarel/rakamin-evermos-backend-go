# 02 - Architecture Rules (STRICT!)

Proyek ini menggunakan **Clean Architecture** berlapis. AI wajib mematuhi aturan berikut:

1. **Isolasi Layer Wajib:** Alur request harus berjalan ketat: `Handler` -> `Service` -> `Repository` -> `Database`. Dilarang melompati layer (misal: Handler memanggil Repository secara langsung, atau Handler mengeksekusi GORM).
2. **Handler (Delivery):** Hanya bertugas mem-parsing request (JSON/Multipart), memanggil Service, dan mengembalikan response JSON yang seragam.
3. **Service (Business Logic):** Tempat segala aturan bisnis, hashing password, kalkulasi idempotency, logika Jitter Cache, dan orkestrasi pemanggilan Repository.
4. **Repository (Data Access):** Satu-satunya tempat yang diizinkan untuk berinteraksi dengan GORM dan Redis. Segala bentuk Query, Transaction (`tx.Begin`), dan Row Locking (`FOR UPDATE`) berada di sini.
5. **DTO (Data Transfer Object):** Gunakan struct terpisah untuk Request/Response di handler, jangan membocorkan struct Model GORM (Entitas) secara langsung ke response JSON jika mengandung data sensitif.
6. **Mencegah Circular Dependency:** Desain package Go harus menghindari *circular import*. Letakkan interface di package yang membutuhkannya, atau buat package khusus untuk domain/tipe bersama.
