Mulai merapikan endpoint berdasarkan URL...


========== 1. AUTHENTICATION ==========
[POST] /auth/login
[POST] /auth/register

========== 2. ALAMAT (ADDRESS) ==========
[GET] /user/alamat
[POST] /user/alamat
[DELETE] /user/alamat/:id
[GET] /user/alamat/:id
[PUT] /user/alamat/:id

========== 3. USER PROFILE ==========
[GET] /user
[PUT] /user

========== 4. CATEGORY (ADMIN) ==========
[GET] /category
[POST] /category
[GET] /category/3
[DELETE] /category/:id
[PUT] /category/:id

========== 5. TOKO (SHOP) ==========
[GET] /toko/:id_toko
[PUT] /toko/:id_toko
[GET] /toko/my
[GET] /toko?limit=10&page=1&nama=244

========== 6. PRODUCT ==========
[POST] /product
[DELETE] /product/:id
[GET] /product/:id
[PUT] /product/:id
[GET] /product?nama_produk=metal&limit=10&page=1&category_id=2&toko_id=4&max_harga=100000&min_harga=1500

========== 7. TRANSACTION ==========
[GET] /trx
[POST] /trx
[GET] /trx/:id

========== 8. WILAYAH (HELPER) ==========
[GET] /provcity/detailcity/:city_id
[GET] /provcity/detailprovince/:prov_id
[GET] /provcity/listcities/:prov_id
[GET] /provcity/listprovincies

Total Endpoint ditemukan: 30