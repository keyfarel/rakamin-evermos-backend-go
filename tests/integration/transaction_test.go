package integration

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"rakamin/internal/core"
	"rakamin/internal/domain/catalog"
	"rakamin/internal/domain/checkout"
	"rakamin/internal/domain/location"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// setupTransactionTestDB prepares an in-memory SQLite database and seeds dummy data.
func setupTransactionTestDB(t *testing.T) (*gorm.DB, checkout.TrxService) {
	dbURI := fmt.Sprintf("file:test_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dbURI), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(
		&core.User{},
		&core.Alamat{},
		&core.Toko{},
		&core.Category{},
		&core.Produk{},
		&core.Trx{},
		&core.DetailTrx{},
		&core.LogProduk{},
	)
	require.NoError(t, err)

	user := core.User{Nama: "Budi", Email: "budi@example.com", KataSandi: "pass", NoHp: "08111"}
	db.Create(&user)

	alamat := core.Alamat{UserID: user.ID, JudulAlamat: "Rumah", DetailAlamat: "Jl. Mawar"}
	db.Create(&alamat)

	toko := core.Toko{UserID: user.ID, NamaToko: "Toko Budi"}
	db.Create(&toko)

	category := core.Category{Nama: "Elektronik"}
	db.Create(&category)

	product := core.Produk{
		TokoID:        toko.ID,
		CategoryID:    category.ID,
		NamaProduk:    "Laptop Gaming",
		HargaKonsumen: 15000000,
		Stok:          50,
		Deskripsi:     "Laptop super kencang",
	}
	db.Create(&product)

	trxRepo := checkout.NewTrxRepository()
	logRepo := checkout.NewLogProdukRepository()
	productRepo := catalog.NewProductRepository(db)
	alamatRepo := location.NewAlamatRepository(db)

	trxService := checkout.NewTrxService(db, trxRepo, logRepo, productRepo, alamatRepo)

	return db, trxService
}

func TestTransaction_ValidCheckout(t *testing.T) {
	db, trxService := setupTransactionTestDB(t)

	var user core.User
	db.First(&user)
	var alamat core.Alamat
	db.First(&alamat)
	var product core.Produk
	db.First(&product)

	req := checkout.TransactionRequest{
		AlamatID: alamat.ID,
		CartItems: []core.CartItem{
			{ProdukID: product.ID, Kuantitas: 1},
		},
	}

	trx, err := trxService.CreateTransaction(user.ID, req)
	require.NoError(t, err)
	assert.NotZero(t, trx.ID)
	assert.Equal(t, "PENDING", trx.Status)
	assert.Equal(t, 15000000, trx.HargaTotal)

	// Validate stock reduction
	var updatedProduct core.Produk
	db.First(&updatedProduct, product.ID)
	assert.Equal(t, 49, updatedProduct.Stok, "Stock should be reduced by 1")

	// Validate log is created
	var logs []core.LogProduk
	db.Find(&logs)
	assert.Len(t, logs, 1, "Should create 1 LogProduk snapshot")
}

func TestTransaction_InsufficientStock(t *testing.T) {
	db, trxService := setupTransactionTestDB(t)

	var user core.User
	db.First(&user)
	var alamat core.Alamat
	db.First(&alamat)
	var product core.Produk
	db.First(&product)

	req := checkout.TransactionRequest{
		AlamatID: alamat.ID,
		CartItems: []core.CartItem{
			{ProdukID: product.ID, Kuantitas: 100}, // Stock is only 50
		},
	}

	_, err := trxService.CreateTransaction(user.ID, req)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient stock")

	// Validate stock is NOT reduced
	var updatedProduct core.Produk
	db.First(&updatedProduct, product.ID)
	assert.Equal(t, 50, updatedProduct.Stok, "Stock should NOT be reduced")
}

func TestTransaction_Concurrency_FlashSale(t *testing.T) {
	db, trxService := setupTransactionTestDB(t)

	var user core.User
	db.First(&user)
	var alamat core.Alamat
	db.First(&alamat)
	var product core.Produk
	db.First(&product)

	// We have 1 product with 50 stock.
	// We will simulate 50 concurrent requests trying to buy 1 item each.
	numRequests := 50
	var wg sync.WaitGroup
	wg.Add(numRequests)

	for i := 0; i < numRequests; i++ {
		go func() {
			defer wg.Done()
			req := checkout.TransactionRequest{
				AlamatID: alamat.ID,
				CartItems: []core.CartItem{
					{ProdukID: product.ID, Kuantitas: 1},
				},
			}
			// Ignore error because we just want to hammer it. If FOR UPDATE works, all 50 should succeed.
			_, _ = trxService.CreateTransaction(user.ID, req)
		}()
	}

	wg.Wait()

	// Validate stock is exactly 0
	var updatedProduct core.Produk
	db.First(&updatedProduct, product.ID)
	assert.Equal(t, 0, updatedProduct.Stok, "Stock should be exactly 0 after 50 concurrent buyers")

	// Validate 50 transactions were created
	var count int64
	db.Model(&core.Trx{}).Count(&count)
	assert.Equal(t, int64(50), count, "There should be exactly 50 transactions")
}

func TestTransaction_IdempotentSnapshot(t *testing.T) {
	db, trxService := setupTransactionTestDB(t)

	var user core.User
	db.First(&user)
	var alamat core.Alamat
	db.First(&alamat)
	var product core.Produk
	db.First(&product)

	req := checkout.TransactionRequest{
		AlamatID: alamat.ID,
		CartItems: []core.CartItem{
			{ProdukID: product.ID, Kuantitas: 1},
		},
	}

	// 1. User A buys the product
	_, err := trxService.CreateTransaction(user.ID, req)
	require.NoError(t, err)

	// 2. User B buys the exact same product
	_, err = trxService.CreateTransaction(user.ID, req)
	require.NoError(t, err)

	// 3. Admin changes the price of the master product
	db.Model(&product).Update("harga_konsumen", 50000000)

	// Validate Idempotent Snapshotting:
	// Since the product didn't change between transaction 1 and 2, 
	// there should ONLY be 1 entry in the LogProduk table!
	var logs []core.LogProduk
	db.Find(&logs)
	assert.Len(t, logs, 1, "There should be ONLY 1 snapshot for identical product properties")

	// The old transactions should retain the old price (15000000) from the snapshot
	var details []core.DetailTrx
	db.Preload("LogProduk").Find(&details)
	require.Len(t, details, 2)
	assert.Equal(t, 15000000, details[0].LogProduk.HargaKonsumen)
	assert.Equal(t, 15000000, details[1].LogProduk.HargaKonsumen)
}
