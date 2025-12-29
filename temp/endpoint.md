# List Endpoint Terimplementasi

## Auth (Public)
POST /register
POST /login

## Categories (Public)
GET /categories

## Products (Public)
GET /products
GET /products/{id}

## Wilayah (API Proxy)
GET /api/provinsi
GET /api/kota/{prov_id}
GET /api/kecamatan/{kota_id}
GET /api/kelurahan/{kec_id}

## My Addresses (Protected)
POST /api/my-addresses
GET /api/my-addresses
PUT /api/my-addresses/{id}
DELETE /api/my-addresses/{id}
GET /api/my-addresses/{id}/wilayah

## My Products (Protected)
POST /api/my-products
GET /api/my-products/{id}
PUT /api/my-products/{id}
DELETE /api/my-products/{id}

## Transactions (Protected)
POST /api/transactions
GET /api/my-transactions

## Categories (Admin)
POST /api/admin/categories
GET /api/admin/categories/{id}
PUT /api/admin/categories/{id}
DELETE /api/admin/categories/{id}
